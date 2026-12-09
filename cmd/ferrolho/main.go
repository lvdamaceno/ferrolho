// Command ferrolho is a local, encrypted manager for env vars, keys and secrets.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/renderimport"
	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/web"
)

var version = "0.1.0"

const usage = `Ferrolho — cofre local e criptografado para variáveis, chaves e segredos.

Uso: ferrolho [--vault CAMINHO] <comando> [argumentos]

Primeiros passos:
  init                          cria o cofre (pede a senha mestra)
  ui [--port N] [--no-open]     abre a interface no navegador (só localhost)

Variáveis (ALVO = projeto/ambiente, ex.: meuapp/production):
  set ALVO CHAVE [VALOR]        grava (sem VALOR: pergunta oculto; "-" lê do stdin)
  get ALVO CHAVE                imprime o valor
  ls [ALVO|PROJETO]             lista projetos, ambientes ou chaves (--show mostra valores)
  rm ALVO CHAVE                 remove uma variável
  rmenv ALVO                    remove ambiente (ou projeto inteiro se só PROJETO)
  run ALVO -- comando args      executa o comando com as variáveis no ambiente (nada em disco)
  import ALVO ARQUIVO.env       importa um .env
  export ALVO                   escreve o .env na saída (--json para JSON)

Segredos livres (tokens, chaves, notas — por projeto):
  secret set PROJETO NOME [VALOR]   |   secret get PROJETO NOME
  secret ls PROJETO                 |   secret rm PROJETO NOME

Render:
  render key [ROTULO]           guarda uma API key do Render (uma por workspace; ROTULO ex.: nome do workspace)
  render keys                   lista os rótulos das keys guardadas
  render key-rm ROTULO          remove uma key
  render services               lista seus serviços
  render import-all             importa TODOS os serviços, agrupados como no Render (não altera o Render)
  render link ALVO SERVICO      liga a um serviço: id srv-..., nome ou Workspace/nome
  render diff ALVO              mostra diferenças (só nomes de chaves)
  render pull ALVO              traz as variáveis do Render para o cofre
  render push ALVO [--yes]      SUBSTITUI as variáveis do serviço pelas do cofre

Outros:
  gen [TAMANHO] [--no-symbols]  gera senha forte
  touchid on|off|status         destravar com Touch ID (macOS; guarda a senha no Keychain)
  passwd                        troca a senha mestra
  backup ARQUIVO                cópia do cofre (já criptografada)
  audit                         histórico de ações (sem valores)
  version

Cofre padrão: ~/.ferrolho/vault.db (ou $FERROLHO_VAULT). Senha: pedida no terminal.`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func defaultPath() string {
	if p := os.Getenv("FERROLHO_VAULT"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ferrolho", "vault.db")
}

func run(args []string) error {
	path := defaultPath()
	if len(args) >= 2 && args[0] == "--vault" {
		path, args = args[1], args[2:]
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version":
		fmt.Println("ferrolho", version)
		return nil
	case "init":
		return cmdInit(path)
	case "ui":
		return cmdUI(path, rest)
	case "gen":
		return cmdGen(rest)
	case "touchid":
		return cmdTouchID(path, rest)
	}

	v, err := unlock(path)
	if err != nil {
		return err
	}
	defer v.Lock()
	switch cmd {
	case "set":
		return cmdSet(v, rest)
	case "get":
		return cmdGet(v, rest)
	case "ls":
		return cmdLs(v, rest)
	case "rm":
		return cmdRm(v, rest)
	case "rmenv":
		return cmdRmEnv(v, rest)
	case "run":
		return cmdRun(v, rest)
	case "import":
		return cmdImport(v, rest)
	case "export":
		return cmdExport(v, rest)
	case "secret":
		return cmdSecret(v, rest)
	case "render":
		return cmdRender(v, rest)
	case "passwd":
		return cmdPasswd(v)
	case "backup":
		return cmdBackup(v, rest)
	case "audit":
		return v.View(func(d *vault.Data) error {
			for _, a := range d.Audit {
				fmt.Printf("%s  %-16s %s\n", a.At.Local().Format("2006-01-02 15:04:05"), a.Action, a.Detail)
			}
			return nil
		})
	}
	return fmt.Errorf("comando desconhecido %q (veja: ferrolho help)", cmd)
}

// ---------- helpers ----------

func readPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(b), err
}

func unlock(path string) (*vault.Vault, error) {
	if !vault.Exists(path) {
		return nil, fmt.Errorf("cofre não encontrado em %s — rode: ferrolho init", path)
	}
	if touchid.Enabled(path) {
		if pw, err := touchid.Get(path); err == nil {
			if v, err := vault.Open(path, pw); err == nil {
				return v, nil
			} else if errors.Is(err, vault.ErrWrongPassword) {
				fmt.Fprintln(os.Stderr, "A senha guardada no Keychain não vale mais. Rode: ferrolho touchid on")
			} else {
				return nil, err
			}
		} else {
			fmt.Fprintln(os.Stderr, "Touch ID não concluído (", err, ") — use a senha mestra.")
		}
	}
	pw, err := readPassword("Senha mestra: ")
	if err != nil {
		return nil, errors.New("não foi possível ler a senha (rode em um terminal interativo)")
	}
	return vault.Open(path, pw)
}

func cmdTouchID(path string, args []string) error {
	if !touchid.Supported() {
		return touchid.ErrUnsupported
	}
	sub := "status"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "status":
		if touchid.Enabled(path) {
			fmt.Println("Touch ID: ATIVADO")
		} else {
			fmt.Println("Touch ID: desativado (ative com: ferrolho touchid on)")
		}
	case "on":
		if !vault.Exists(path) {
			return errors.New("crie o cofre primeiro: ferrolho init")
		}
		fmt.Fprintln(os.Stderr, "A senha mestra ficará guardada no Keychain deste Mac e só será liberada após Touch ID (ou a senha de login do Mac).\n"+
			"Isso é mais prático, porém menos seguro que digitar a senha: quem usar seu Mac desbloqueado com sua digital/senha terá acesso ao cofre.\n"+
			"A senha mestra continua protegendo o arquivo do cofre se ele vazar.")
		pw, err := readPassword("Senha mestra: ")
		if err != nil {
			return err
		}
		v, err := vault.Open(path, pw) // validates the password before storing it
		if err != nil {
			return err
		}
		v.Lock()
		if err := touchid.Enable(path, pw); err != nil {
			return err
		}
		fmt.Println("Touch ID ativado.")
	case "off":
		touchid.Disable(path)
		fmt.Println("Touch ID desativado; a senha foi apagada do Keychain.")
	default:
		return errors.New("uso: ferrolho touchid on|off|status")
	}
	return nil
}

func target(s string) (project, env string) {
	project, env, _ = strings.Cut(s, "/")
	return
}

func needEnv(s string) (string, string, error) {
	p, e := target(s)
	if p == "" {
		return "", "", errors.New("informe PROJETO/AMBIENTE")
	}
	if e == "" {
		e = "default"
	}
	return p, e, nil
}

// valueArg returns args[0] if present, "-" reads stdin, otherwise prompts hidden.
func valueArg(args []string, prompt string) (string, error) {
	if len(args) > 0 {
		if args[0] == "-" {
			b, err := io.ReadAll(os.Stdin)
			return strings.TrimRight(string(b), "\r\n"), err
		}
		return strings.Join(args, " "), nil
	}
	return readPassword(prompt)
}

func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// ---------- commands ----------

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
	v, err := vault.Create(path, pw, vault.DefaultKDF)
	if err != nil {
		return err
	}
	v.Lock()
	fmt.Println("Cofre criado em", path)
	return nil
}

func cmdUI(path string, args []string) error {
	fs := flag.NewFlagSet("ui", flag.ExitOnError)
	port := fs.Int("port", 0, "porta (0 = aleatória)")
	noOpen := fs.Bool("no-open", false, "não abrir o navegador")
	static := fs.String("static-dir", "", "(desenvolvimento) servir a interface desta pasta; basta atualizar a página")
	idle := fs.Duration("idle", 10*time.Minute, "travar após inatividade")
	reauth := fs.Duration("reauth", 5*time.Minute, "pedir a senha de novo para ver valores após este tempo (0 desativa)")
	_ = fs.Parse(args)
	s := web.New(path, *idle)
	s.StaticDir = *static
	s.Reauth = *reauth
	ln, err := s.Listen(*port)
	if err != nil {
		return err
	}
	url := "http://" + ln.Addr().String()
	fmt.Println("Ferrolho rodando em", url, "(somente nesta máquina). Ctrl+C para encerrar.")
	if !*noOpen {
		openBrowser(url)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return s.Serve(ctx, ln)
}

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	_ = c.Start()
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

func confirm(q string) bool {
	fmt.Fprintf(os.Stderr, "%s [s/N] ", q)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "s" || line == "y" || line == "sim" || line == "yes"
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

func cmdImport(v *vault.Vault, args []string) error {
	if len(args) != 2 {
		return errors.New("uso: ferrolho import PROJETO/AMBIENTE ARQUIVO.env")
	}
	p, e, err := needEnv(args[0])
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	vars, err := vault.ParseDotenv(string(raw))
	if err != nil {
		return err
	}
	err = v.Update(func(d *vault.Data) error {
		for k, val := range vars {
			if err := d.SetVar(p, e, k, val); err != nil {
				return err
			}
		}
		d.Log("env.import", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(vars)))
		return nil
	})
	if err == nil {
		fmt.Printf("%d variáveis importadas para %s/%s\n", len(vars), p, e)
	}
	return err
}

func cmdExport(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "saída JSON")
	if len(args) == 0 {
		return errors.New("uso: ferrolho export PROJETO/AMBIENTE [--json]")
	}
	tgt := args[0]
	_ = fs.Parse(args[1:])
	p, e, err := needEnv(tgt)
	if err != nil {
		return err
	}
	return v.Update(func(d *vault.Data) error {
		en, err := d.Env(p, e)
		if err != nil {
			return err
		}
		m := map[string]string{}
		for k, s := range en.Vars {
			m[k] = s.Value
		}
		d.Log("env.export", p+"/"+e)
		if *asJSON {
			return writeJSON(m)
		}
		fmt.Print(vault.FormatDotenv(m))
		return nil
	})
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
	if len(args) != 1 {
		return errors.New("uso: ferrolho backup ARQUIVO")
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

// ---------- Render ----------

func renderClient(v *vault.Vault, label string) (*render.Client, error) {
	var key string
	err := v.View(func(d *vault.Data) (err error) { key, err = d.RenderKeyFor(label); return })
	if err != nil {
		return nil, errors.New("API key do Render não configurada — rode: ferrolho render key")
	}
	return render.New(key), nil
}

func linkedService(v *vault.Vault, tgt string) (project, env, id, ws, label string, local map[string]string, err error) {
	project, env, err = needEnv(tgt)
	if err != nil {
		return
	}
	err = v.View(func(d *vault.Data) error {
		e, err := d.Env(project, env)
		if err != nil {
			return err
		}
		if e.RenderServiceID == "" {
			return errors.New("ambiente não ligado ao Render — rode: ferrolho render link")
		}
		id, ws, label = e.RenderServiceID, e.RenderWorkspace, e.RenderKeyLabel
		local = map[string]string{}
		for k, s := range e.Vars {
			local[k] = s.Value
		}
		return nil
	})
	return
}

func cmdRender(v *vault.Vault, args []string) error {
	if len(args) == 0 {
		return errors.New("uso: ferrolho render key|services|link|diff|pull|push")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	sub, rest := args[0], args[1:]
	switch sub {
	case "key":
		label := "default"
		if len(rest) > 0 {
			label = rest[0]
		}
		k, err := readPassword("API key do Render (" + label + "): ")
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.SetRenderKey(label, k) })
	case "keys":
		return v.View(func(d *vault.Data) error {
			for _, k := range d.Settings.RenderKeys {
				fmt.Println(k.Label)
			}
			return nil
		})
	case "import-all":
		rep, err := renderimport.All(ctx, v)
		if err != nil {
			return err
		}
		for _, e := range rep.Errors {
			fmt.Fprintln(os.Stderr, "aviso:", e)
		}
		for _, l := range rep.Results {
			if l.Error != "" {
				fmt.Printf("✗ %-40s %s\n", l.Service, l.Error)
				continue
			}
			extra := ""
			if l.Skipped > 0 {
				extra = fmt.Sprintf(" (%d ignoradas)", l.Skipped)
			}
			fmt.Printf("✓ %-50s %d variáveis%s\n", l.Project, l.Count, extra)
		}
		return nil
	case "key-rm":
		if len(rest) != 1 {
			return errors.New("uso: ferrolho render key-rm ROTULO")
		}
		return v.Update(func(d *vault.Data) error { return d.DeleteRenderKey(rest[0]) })
	}
	var keys []render.Keyed
	_ = v.View(func(d *vault.Data) error {
		for _, k := range d.Settings.RenderKeys {
			keys = append(keys, render.Keyed{Label: k.Label, Key: k.Key})
		}
		return nil
	})
	if len(keys) == 0 {
		return errors.New("API key do Render não configurada — rode: ferrolho render key")
	}
	switch sub {
	case "services":
		svcs, errs := render.AllServices(ctx, keys)
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, "aviso:", e)
		}
		for _, s := range svcs {
			fmt.Printf("%-24s %-26s %-30s %s\n", s.OwnerName, s.ID, s.Name, s.Type)
		}
		return nil
	case "link":
		if len(rest) != 2 {
			return errors.New("uso: ferrolho render link PROJETO/AMBIENTE SERVICO")
		}
		p, e, err := needEnv(rest[0])
		if err != nil {
			return err
		}
		svcs, errs := render.AllServices(ctx, keys)
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, "aviso:", e)
		}
		// SERVICO can be: srv-id, "Workspace/nome", or a plain name (must be unique across workspaces)
		var match []render.KeyedService
		for _, s := range svcs {
			if s.ID == rest[1] || s.Name == rest[1] || s.OwnerName+"/"+s.Name == rest[1] {
				match = append(match, s)
			}
		}
		if len(match) == 0 {
			return fmt.Errorf("serviço %q não encontrado (veja: ferrolho render services)", rest[1])
		}
		if len(match) > 1 {
			return fmt.Errorf("%q existe em mais de um workspace; use \"Workspace/nome\" ou o id srv-...", rest[1])
		}
		svc := match[0]
		return v.Update(func(d *vault.Data) error {
			en, err := d.EnsureEnv(p, e)
			if err != nil {
				return err
			}
			en.RenderServiceID, en.RenderWorkspace, en.RenderKeyLabel = svc.ID, svc.OwnerName, svc.KeyLabel
			d.Log("render.link", p+"/"+e+" → "+svc.OwnerName+"/"+svc.ID)
			fmt.Printf("%s/%s ligado a %s / %s\n", p, e, svc.OwnerName, svc.Name)
			return nil
		})
	case "diff", "pull", "push":
		if len(rest) < 1 {
			return fmt.Errorf("uso: ferrolho render %s PROJETO/AMBIENTE", sub)
		}
		p, e, id, ws, label, local, err := linkedService(v, rest[0])
		if err != nil {
			return err
		}
		c, err := renderClient(v, label)
		if err != nil {
			return err
		}
		remote, err := c.EnvVars(ctx, id)
		if err != nil {
			return err
		}
		d := render.Compare(local, remote)
		switch sub {
		case "diff":
			printDiff(d)
		case "pull":
			return v.Update(func(dd *vault.Data) error {
				for k, val := range remote {
					if err := dd.SetVar(p, e, k, val); err != nil {
						return err
					}
				}
				dd.Log("render.pull", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(remote)))
				fmt.Printf("%d variáveis trazidas do Render\n", len(remote))
				return nil
			})
		case "push":
			fmt.Printf("Destino: workspace %q, serviço %s\n", ws, id)
			printDiff(d)
			if d.Empty() {
				return nil
			}
			yes := len(rest) > 1 && rest[1] == "--yes"
			if !yes {
				fmt.Fprintln(os.Stderr, "ATENÇÃO: isso SUBSTITUI todas as variáveis do serviço (as 'removidas' acima serão apagadas no Render).")
				if !confirm("Enviar ao Render?") {
					return errors.New("cancelado")
				}
			}
			if err := c.SetEnvVars(ctx, id, local); err != nil {
				return err
			}
			_ = v.Update(func(dd *vault.Data) error {
				dd.Log("render.push", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(local)))
				return nil
			})
			fmt.Println("Enviado.")
		}
		return nil
	}
	return fmt.Errorf("subcomando desconhecido %q", sub)
}

func printDiff(d render.Diff) {
	if d.Empty() {
		fmt.Println("Sem diferenças.")
		return
	}
	show := func(sign, title string, keys []string) {
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s %s  (%s)\n", sign, k, title)
		}
	}
	show("+", "nova no Render", d.Added)
	show("~", "alterada", d.Changed)
	show("-", "será removida do Render", d.Removed)
}
