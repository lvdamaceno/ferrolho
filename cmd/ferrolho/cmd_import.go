package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/lvdamaceno/ferrolho/internal/importers"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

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

func cmdImportFrom(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("import-from", flag.ExitOnError)
	format := fs.String("format", "auto", "auto | bitwarden-json | csv")
	project := fs.String("project", "Importados", "projeto para itens sem pasta")
	onDup := fs.String("on-duplicate", "keep", "se a senha for diferente da guardada: keep (mantém as duas) | skip | update (troca; a antiga vai para o histórico). Sem a opção, num terminal, o Ferrolho pergunta")
	dry := fs.Bool("dry-run", false, "só mostra o que aconteceria, sem gravar")
	if len(args) == 0 {
		return errors.New("uso: ferrolho import-from [--format auto] ARQUIVO [--project NOME] [--on-duplicate keep|skip|update] [--dry-run]")
	}
	file := args[0]
	_ = fs.Parse(args[1:])
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	items, err := importers.Parse(*format, raw)
	if err != nil {
		return err
	}
	explicit := false
	fs.Visit(func(f *flag.Flag) { explicit = explicit || f.Name == "on-duplicate" })
	opt := vault.ImportOptions{DefaultProject: *project, OnDuplicate: *onDup, DryRun: *dry}
	if !explicit && !*dry && term.IsTerminal(int(os.Stdin.Fd())) {
		opt.Decide = askDuplicate()
	}
	var rep vault.ImportReport
	run := func(d *vault.Data) (err error) { rep, err = d.ImportWith(items, opt); return }
	if *dry {
		if err := v.View(run); err != nil {
			return err
		}
	} else if err := v.Update(run); err != nil {
		return err
	}
	prefix := ""
	if *dry {
		prefix = "[simulação, nada foi gravado] "
	}
	fmt.Printf("%s%d itens encontrados: %d novos, %d já existiam iguais, %d com conflito (senha ou dados diferentes).\n", prefix, len(items), rep.New, rep.Identical, rep.Conflicts)
	if rep.Conflicts > 0 {
		fmt.Printf("%sConflitos: %d mantidos como cópia, %d ignorados, %d atualizados (modo %s).\n", prefix, rep.Added, rep.Skipped, rep.Updated, *onDup)
	}
	if !*dry {
		fmt.Println("Apague o arquivo exportado: ele contém suas senhas em texto puro.")
	}
	return nil
}

// askDuplicate pergunta o que fazer quando a senha importada difere da guardada.
// Lembra a resposta "para todos" até o fim da importação. Nunca mostra senhas.
func askDuplicate() func(vault.ImportConflict) string {
	sticky := ""
	return func(c vault.ImportConflict) string {
		if sticky != "" {
			return sticky
		}
		who := c.Existing
		if c.Site != "" || c.User != "" {
			who = fmt.Sprintf("%s (%s, %s)", c.Existing, c.Site, c.User)
		}
		fmt.Fprintf(os.Stderr, "\nA senha de %q em %q é diferente da que está no arquivo.\n", who, c.Project)
		for {
			fmt.Fprint(os.Stderr, "  [a] atualizar  [m] manter as duas  [p] pular  [ta] atualizar todas  [tm] manter todas  (padrão: m): ")
			line, err := stdinReader.ReadString('\n')
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "a":
				return vault.DupUpdate
			case "", "m":
				return vault.DupKeep
			case "p":
				return vault.DupSkip
			case "ta":
				sticky = vault.DupUpdate
				return sticky
			case "tm":
				sticky = vault.DupKeep
				return sticky
			}
			if err != nil {
				return vault.DupKeep
			}
		}
	}
}

// varImportOptions lê --on-conflict keep|update. Sem a opção, num terminal, pergunta
// a cada variável que já existe com valor diferente; sem terminal, mantém o valor atual.
func varImportOptions(args []string) (vault.VarImportOptions, error) {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	mode := fs.String("on-conflict", "", "se a variável já existir com outro valor: keep (padrão) | update (o antigo vai para o histórico). Sem a opção, num terminal, o Ferrolho pergunta")
	if err := fs.Parse(args); err != nil {
		return vault.VarImportOptions{}, err
	}
	if fs.NArg() > 0 {
		return vault.VarImportOptions{}, fmt.Errorf("argumento inesperado %q", fs.Arg(0))
	}
	if *mode != "" && *mode != vault.VarKeep && *mode != vault.VarUpdate {
		return vault.VarImportOptions{}, fmt.Errorf("--on-conflict deve ser keep ou update")
	}
	o := vault.VarImportOptions{OnConflict: *mode}
	if *mode == "" && term.IsTerminal(int(os.Stdin.Fd())) {
		o.Decide = askVarConflict()
	}
	return o, nil
}

func askVarConflict() func(vault.VarConflict) string {
	sticky := ""
	return func(c vault.VarConflict) string {
		if sticky != "" {
			return sticky
		}
		fmt.Fprintf(os.Stderr, "\nA variável %s em %s/%s tem valor diferente no serviço.\n", c.Key, c.Project, c.Env)
		for {
			fmt.Fprint(os.Stderr, "  [a] atualizar  [m] manter a atual  [ta] atualizar todas  [tm] manter todas  (padrão: m): ")
			line, err := stdinReader.ReadString('\n')
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "a":
				return vault.VarUpdate
			case "", "m":
				return vault.VarKeep
			case "ta":
				sticky = vault.VarUpdate
				return sticky
			case "tm":
				sticky = vault.VarKeep
				return sticky
			}
			if err != nil {
				return vault.VarKeep
			}
		}
	}
}
