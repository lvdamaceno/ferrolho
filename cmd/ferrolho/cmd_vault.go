package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

func cmdInit(path string) error {
	if vault.Exists(path) {
		return vault.ErrExists
	}
	fmt.Fprintln(os.Stderr, "Crie a senha mestra. Ela NÃO pode ser recuperada se for esquecida. Use uma frase longa.")
	pw, err := readPassword("Nova senha mestra: ")
	if err != nil {
		return err
	}
	pw2, err := readPassword("Repita a senha: ")
	if err != nil {
		return err
	}
	if pw != pw2 {
		return errors.New("as senhas não conferem")
	}
	kf, err := readKeyFile()
	if err != nil {
		return err
	}
	v, err := vault.CreateWithKeyFile(path, pw, kf, vault.DefaultKDF)
	if err != nil {
		return err
	}
	v.Lock()
	fmt.Println("Cofre criado em", path)
	return nil
}

func cmdGen(args []string) error {
	fs := flag.NewFlagSet("gen", flag.ExitOnError)
	noSym := fs.Bool("no-symbols", false, "só letras e números")
	// allow the length before flags
	n := 24
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		fmt.Sscanf(args[0], "%d", &n)
		args = args[1:]
	}
	_ = fs.Parse(args)
	p, err := vault.GeneratePassword(n, !*noSym)
	if err != nil {
		return err
	}
	fmt.Println(p)
	return nil
}

func cmdSet(v *vault.Vault, args []string) error {
	if len(args) < 2 {
		return errors.New("uso: ferrolho set PROJETO/AMBIENTE CHAVE [VALOR]")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	val, err := valueArg(args[2:], "Valor: ")
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error { return d.SetVar(p, e, args[1], val) })
}

func cmdGet(v *vault.Vault, args []string) error {
	if len(args) != 2 {
		return errors.New("uso: ferrolho get PROJETO/AMBIENTE CHAVE")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error {
		s, err := d.GetVar(p, e, args[1])
		if err != nil {
			return err
		}
		d.Log("var.read", p+"/"+e+" "+args[1])
		fmt.Println(s.Value)
		return nil
	})
}

func cmdLs(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("ls", flag.ExitOnError)
	show := fs.Bool("show", false, "mostrar valores")
	asJSON := fs.Bool("json", false, "saída JSON")
	var tgt string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		tgt, args = args[0], args[1:]
	}
	_ = fs.Parse(args)
	return v.View(func(d *vault.Data) error {
		p, e := target(tgt)
		switch {
		case p == "":
			names := vault.SortedKeys(d.Projects)
			if *asJSON {
				return writeJSON(names)
			}
			for _, n := range names {
				pr := d.Projects[n]
				fmt.Printf("%s  (ambientes: %s; segredos: %d)\n", n, strings.Join(vault.SortedKeys(pr.Envs), ", "), len(pr.Secrets))
			}
		case e == "":
			pr, err := d.Project(p)
			if err != nil {
				return err
			}
			if *asJSON {
				return writeJSON(map[string]any{"envs": vault.SortedKeys(pr.Envs), "secrets": vault.SortedKeys(pr.Secrets)})
			}
			for _, n := range vault.SortedKeys(pr.Envs) {
				fmt.Printf("%s/%s  (%d variáveis)\n", p, n, len(pr.Envs[n].Vars))
			}
		default:
			env, err := d.Env(p, e)
			if err != nil {
				return err
			}
			out := map[string]string{}
			for k, s := range env.Vars {
				if *show {
					out[k] = s.Value
				} else {
					out[k] = "••••"
				}
			}
			if *asJSON {
				return writeJSON(out)
			}
			for _, k := range vault.SortedKeys(out) {
				fmt.Printf("%s=%s\n", k, out[k])
			}
		}
		return nil
	})
}

func cmdRm(v *vault.Vault, args []string) error {
	if len(args) != 2 {
		return errors.New("uso: ferrolho rm PROJETO/AMBIENTE CHAVE")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error { return d.DeleteVar(p, e, args[1]) })
}

func cmdRmEnv(v *vault.Vault, args []string) error {
	if len(args) != 1 {
		return errors.New("uso: ferrolho rmenv PROJETO[/AMBIENTE]")
	}
	p, e := target(args[0])
	if !confirm(fmt.Sprintf("Excluir %q definitivamente?", args[0])) {
		return errors.New("cancelado")
	}
	return v.Update(func(d *vault.Data) error { return d.DeleteEnv(p, e) })
}

func cmdRun(v *vault.Vault, args []string) error {
	if len(args) < 3 || args[1] != "--" {
		return errors.New("uso: ferrolho run PROJETO/AMBIENTE -- comando [args]")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	env := os.Environ()
	err = v.Update(func(d *vault.Data) error {
		en, err := d.Env(p, e)
		if err != nil {
			return err
		}
		for k, s := range en.Vars {
			env = append(env, k+"="+s.Value)
		}
		d.Log("run", p+"/"+e+" "+args[2])
		return nil
	})
	if err != nil {
		return err
	}
	v.Lock() // key is wiped before the child runs
	c := exec.Command(args[2], args[3:]...)
	c.Env, c.Stdin, c.Stdout, c.Stderr = env, os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			os.Exit(ee.ExitCode())
		}
		return err
	}
	return nil
}

func cmdSecret(v *vault.Vault, args []string) error {
	if len(args) < 2 {
		return errors.New("uso: ferrolho secret set|get|ls|rm PROJETO [NOME] [VALOR]")
	}
	sub, project := args[0], args[1]
	need := func() (string, error) {
		if len(args) < 3 {
			return "", errors.New("informe o NOME do segredo")
		}
		return args[2], nil
	}
	switch sub {
	case "set":
		name, err := need()
		if err != nil {
			return err
		}
		val, err := valueArg(args[3:], "Valor: ")
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.SetSecret(project, name, val) })
	case "get":
		name, err := need()
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error {
			s, err := d.GetSecret(project, name)
			if err != nil {
				return err
			}
			d.Log("secret.read", project+" "+name)
			fmt.Println(s.Value)
			return nil
		})
	case "ls":
		return v.View(func(d *vault.Data) error {
			p, err := d.Project(project)
			if err != nil {
				return err
			}
			for _, n := range vault.SortedKeys(p.Secrets) {
				fmt.Println(n)
			}
			return nil
		})
	case "rm":
		name, err := need()
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.DeleteSecret(project, name) })
	}
	return fmt.Errorf("subcomando desconhecido %q", sub)
}

func cmdPasswd(v *vault.Vault) error {
	pw, err := readPassword("Nova senha mestra: ")
	if err != nil {
		return err
	}
	pw2, err := readPassword("Repita a senha: ")
	if err != nil {
		return err
	}
	if pw != pw2 {
		return errors.New("as senhas não conferem")
	}
	if err := v.ChangePassword(pw, vault.DefaultKDF); err != nil {
		return err
	}
	if touchid.Enabled(v.Path()) {
		return touchid.Store(v.Path(), pw) // keep Keychain copy in sync
	}
	return nil
}

func cmdBackup(v *vault.Vault, args []string) error {
	if len(args) >= 1 {
		switch args[0] {
		case "now":
			p, err := v.BackupNow(time.Now())
			if err != nil {
				return err
			}
			if p == "" {
				fmt.Println("Nada mudou desde o último backup.")
			} else {
				fmt.Println("Backup criado:", p)
			}
			return nil
		case "list":
			list, err := vault.ListBackups(v.Path())
			for _, f := range list {
				if fi, e := os.Stat(f); e == nil {
					fmt.Printf("%s  %8d bytes  %s\n", fi.ModTime().Format("2006-01-02 15:04:05"), fi.Size(), f)
				}
			}
			return err
		case "rehearse":
			return cmdBackupRehearse(args[1:])
		case "verify":
			if len(args) != 2 {
				return errors.New("uso: ferrolho backup verify ARQUIVO")
			}
			pw, err := readPassword("Senha mestra do backup: ")
			if err != nil {
				return err
			}
			kf, err := readKeyFile()
			if err != nil {
				return err
			}
			n, err := vault.VerifyBackup(args[1], pw, kf)
			if err != nil {
				return err
			}
			fmt.Printf("OK: backup íntegro e abre com a senha informada (%d projetos).\n", n)
			return nil
		}
	}
	if len(args) != 1 {
		return errors.New("uso: ferrolho backup ARQUIVO | now | list | verify ARQUIVO | rehearse ARQUIVO [BUSCA] [--recovery]")
	}
	if _, err := os.Stat(args[0]); err == nil {
		return errors.New("o arquivo de destino já existe")
	}
	raw, err := os.ReadFile(v.Path())
	if err != nil {
		return err
	}
	if err := os.WriteFile(args[0], raw, 0o600); err != nil {
		return err
	}
	fmt.Println("Backup criptografado salvo em", args[0])
	return nil
}

// ---------- connectors ----------

func cmdTrash(v *vault.Vault, args []string) error {
	sub := "list"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "list":
		return v.View(func(d *vault.Data) error {
			for _, t := range d.Trash {
				fmt.Printf("%s  %-8s %s/%s %s  (apagado em %s)\n", t.ID, t.Kind, t.Project, t.Env, t.Name, t.DeletedAt.Local().Format("2006-01-02 15:04"))
			}
			return nil
		})
	case "restore", "purge":
		if len(args) != 2 {
			return errors.New("uso: ferrolho trash " + sub + " ID")
		}
		return v.Update(func(d *vault.Data) error {
			if sub == "restore" {
				return d.RestoreTrash(args[1])
			}
			return d.PurgeTrash(args[1])
		})
	case "empty":
		if !confirm("Esvaziar a lixeira definitivamente?") {
			return errors.New("cancelado")
		}
		return v.Update(func(d *vault.Data) error { d.EmptyTrash(); return nil })
	}
	return errors.New("uso: ferrolho trash list|restore ID|purge ID|empty")
}

func cmdHealth(v *vault.Vault) error {
	return v.View(func(d *vault.Data) error {
		h := d.Health(time.Now())
		show := func(title string, refs []vault.ItemRef) {
			if len(refs) == 0 {
				return
			}
			fmt.Printf("%s (%d)\n", title, len(refs))
			for _, r := range refs {
				extra := ""
				if r.Detail != "" {
					extra = "  [" + r.Detail + "]"
				}
				fmt.Printf("  - %s/%s %s%s\n", r.Project, r.Env, r.Name, extra)
			}
		}
		fmt.Printf("%d itens analisados.\n", h.Total)
		show("Senhas fracas", h.Weak)
		for _, g := range h.Reused {
			show("Mesma senha em vários itens", g)
		}
		show("Antigas / sem troca (dias)", h.Old)
		show("Expirando ou expirados", h.Expiring)
		if len(h.Weak)+len(h.Reused)+len(h.Old)+len(h.Expiring) == 0 {
			fmt.Println("Tudo certo.")
		}
		return nil
	})
}

func cmdTOTP(v *vault.Vault, args []string) error {
	if len(args) < 2 {
		return errors.New("uso: ferrolho totp PROJETO NOME   |   ferrolho totp PROJETO/AMBIENTE CHAVE")
	}
	p, e := target(args[0])
	var seed string
	if err := v.View(func(d *vault.Data) error {
		it, err := d.Item(p, e, args[1])
		if err != nil {
			return err
		}
		seed = it.TOTP
		return nil
	}); err != nil {
		return err
	}
	if seed == "" {
		return errors.New("este item não tem TOTP configurado")
	}
	code, left, err := vault.TOTPCode(seed, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("%s  (expira em %ds)\n", code, left)
	return nil
}

// cmdBackupRehearse ensaia a recuperação de um backup: abre o arquivo só na memória (nada é escrito nem
// substituído), mostra as contagens e, se houver BUSCA, os nomes que casam (nunca os valores).
// Com --recovery, pede a chave de recuperação em vez da senha mestra.
func cmdBackupRehearse(args []string) error {
	var file, query string
	recovery := false
	for _, a := range args {
		switch {
		case a == "--recovery":
			recovery = true
		case file == "":
			file = a
		case query == "":
			query = a
		default:
			return errors.New("uso: ferrolho backup rehearse ARQUIVO [BUSCA] [--recovery]")
		}
	}
	if file == "" {
		return errors.New("uso: ferrolho backup rehearse ARQUIVO [BUSCA] [--recovery]")
	}
	needKF, hasRec, err := vault.BackupFileInfo(file)
	if err != nil {
		return err
	}
	var c vault.RehearsalCreds
	if recovery {
		if !hasRec {
			return errors.New("este backup não tem chave de recuperação")
		}
		if c.RecoveryKey, err = readSecret("Chave de recuperação do backup: "); err != nil {
			return err
		}
	} else {
		if c.Password, err = readSecret("Senha mestra do backup: "); err != nil {
			return err
		}
		if needKF {
			if c.KeyFile, err = readKeyFile(); err != nil {
				return err
			}
			if c.KeyFile == nil {
				return errors.New("este backup exige o arquivo-chave: use --keyfile ou $FERROLHO_KEYFILE")
			}
		}
	}
	r, err := vault.RehearseBackup(file, c, query)
	if err != nil {
		return err
	}
	fmt.Printf("OK: o backup abre. %d projetos, %d ambientes, %d variáveis, %d segredos.\n", r.Projects, r.Envs, r.Vars, r.Secrets)
	if r.Searched {
		fmt.Printf("Busca %q: %d resultado(s).\n", query, r.MatchesN)
		for _, m := range r.Matches {
			loc := m.Project
			if m.Env != "" {
				loc += "/" + m.Env
			}
			fmt.Printf("  %s  %s (%s)\n", loc, m.Name, m.Kind)
		}
	}
	fmt.Println("Nada foi escrito nem restaurado: o cofre ativo continua como estava.")
	return nil
}
