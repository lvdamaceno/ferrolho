package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lvdamaceno/ferrolho/internal/share"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

func cmdShare(v *vault.Vault, args []string) error {
	if len(args) != 1 || args[0] != "address" {
		return errors.New("uso: ferrolho share address")
	}
	var addr string
	if err := v.Update(func(d *vault.Data) (err error) { addr, err = d.ShareAddress(); return }); err != nil {
		return err
	}
	fp, _ := share.Fingerprint(addr)
	fmt.Println(addr)
	fmt.Fprintf(os.Stderr, "Impressão digital: %s  (confirme por voz com quem vai enviar)\n", fp)
	return nil
}

func cmdSend(args []string) error {
	fs := flag.NewFlagSet("send", flag.ExitOnError)
	to := fs.String("to", "", "endereço de recebimento (ferrolho1...)")
	name := fs.String("name", "", "nome do segredo")
	note := fs.String("note", "", "observação opcional")
	out := fs.String("out", "segredo.ferrolho", "arquivo de saída (- para a tela)")
	_ = fs.Parse(args)
	if *to == "" {
		return errors.New("uso: ferrolho send --to ENDERECO [--name NOME] [--note TXT] [--out ARQ]")
	}
	fp, err := share.Fingerprint(*to)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Destinatário (impressão digital %s). Confirme com a pessoa por outro canal.\n", fp)
	var val string
	if stat, e := os.Stdin.Stat(); e == nil && stat.Mode()&os.ModeCharDevice == 0 {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		val = strings.TrimRight(string(b), "\r\n")
	} else if val, err = readPassword("Segredo (não aparece na tela): "); err != nil {
		return err
	}
	text, err := share.Seal(*to, share.Payload{Name: *name, Value: val, Note: *note})
	if err != nil {
		return err
	}
	if *out == "-" {
		fmt.Print(text)
		return nil
	}
	if _, err := os.Stat(*out); err == nil {
		return fmt.Errorf("%s já existe; escolha outro nome com --out", *out)
	}
	if err := os.WriteFile(*out, []byte(text), 0o600); err != nil {
		return err
	}
	fmt.Println("Arquivo criptografado criado:", *out, "— pode enviar por WhatsApp; só o dono do endereço consegue abrir.")
	return nil
}

func cmdReceive(v *vault.Vault, args []string) error {
	fs := flag.NewFlagSet("receive", flag.ExitOnError)
	env := fs.String("env", "", "guardar como variável neste ambiente (em vez de segredo)")
	name := fs.String("name", "", "nome a usar (padrão: o que o remetente informou)")
	showNote := fs.Bool("show-note", false, "imprimir a observação do remetente (por padrão ela não aparece na saída)")
	if len(args) < 2 {
		return errors.New("uso: ferrolho receive ARQUIVO PROJETO [--env AMBIENTE] [--name NOME] [--show-note]")
	}
	file, project := args[0], args[1]
	_ = fs.Parse(args[2:])
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	raw, err := share.ReadLimited(f)
	f.Close()
	if err != nil {
		return err
	}
	var p *share.Payload
	var saved string
	if err := v.Update(func(d *vault.Data) (err error) {
		p, saved, err = d.ReceiveSealed(raw, project, *env, *name)
		return
	}); err != nil {
		return err
	}
	where := project + " (segredo)"
	if *env != "" {
		where = project + "/" + *env + " (variável)"
	}
	fmt.Printf("Recebido e guardado em %s como %q.\n", where, saved)
	// A observação pode ser sensível (e a saída vai para histórico, logs de CI, gravações de tela): só com --show-note.
	if p.Note != "" {
		if *showNote {
			fmt.Println("Observação do remetente:", p.Note)
		} else {
			fmt.Println("O remetente incluiu uma observação (não exibida; use --show-note para vê-la).")
		}
	}
	return nil
}

// ---------- Render ----------
