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
	"golang.org/x/term"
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
	overwrite := fs.Bool("overwrite", false, "se já existir um item com esse nome, substituí-lo (o valor antigo vai para o histórico)")
	yes := fs.Bool("yes", false, "gravar sem perguntar (em terminal interativo)")
	if len(args) < 2 {
		return errors.New("uso: ferrolho receive ARQUIVO PROJETO [--env AMBIENTE] [--name NOME] [--overwrite] [--yes] [--show-note]")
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
	interactive := receiveInteractive()
	target := *name
	replace := *overwrite
	for {
		var pv *vault.ReceivePreview
		if err := v.View(func(d *vault.Data) (err error) { pv, err = d.PreviewSealed(raw, project, *env, target); return }); err != nil {
			return err
		}
		fmt.Fprint(os.Stderr, describeReceive(pv))
		if pv.Exists && !replace {
			if !interactive {
				return fmt.Errorf("%w (%q em %q): use --name para outro nome ou --overwrite para substituir", vault.ErrReceiveCollision, pv.Name, project)
			}
			fmt.Fprint(os.Stderr, "Já existe. [r] renomear  [s] substituir  [c] cancelar (padrão: c): ")
			switch strings.ToLower(strings.TrimSpace(readLine())) {
			case "r":
				fmt.Fprint(os.Stderr, "Novo nome: ")
				target = strings.TrimSpace(readLine())
				continue
			case "s":
				replace = true
			default:
				return errors.New("cancelado: nada foi gravado")
			}
		} else if interactive && !*yes {
			fmt.Fprint(os.Stderr, "Gravar? [s/N] ")
			if a := strings.ToLower(strings.TrimSpace(readLine())); a != "s" && a != "sim" && a != "y" && a != "yes" {
				return errors.New("cancelado: nada foi gravado")
			}
		}
		var p *share.Payload
		var saved string
		// A colisão é conferida de novo dentro da escrita: se algo mudou desde a pré-visualização, nada é gravado.
		opt := vault.ReceiveOpts{Replace: replace}
		if !replace {
			opt.ReplaceAt = pv.ReplaceToken
		}
		err := v.Update(func(d *vault.Data) (err error) {
			p, saved, err = d.ReceiveSealed(raw, project, *env, target, opt)
			return
		})
		if errors.Is(err, vault.ErrReceiveCollision) && interactive {
			fmt.Fprintln(os.Stderr, "O destino mudou desde a pré-visualização; conferindo de novo.")
			replace = false
			continue
		}
		if err != nil {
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
}

// describeReceive mostra nome e destino antes de gravar. O valor nunca é exibido.
func describeReceive(pv *vault.ReceivePreview) string {
	var b strings.Builder
	dest := pv.Project + " (segredo)"
	if pv.Kind == "var" {
		dest = pv.Project + "/" + pv.Env + " (variável)"
	}
	fmt.Fprintf(&b, "Mensagem aberta. Será guardada em %s como %q", dest, pv.Name)
	if pv.NewProject {
		b.WriteString(" (projeto novo)")
	}
	b.WriteString(".\n")
	if pv.SenderName != "" && pv.SenderName != pv.Name {
		fmt.Fprintf(&b, "Nome sugerido pelo remetente: %q.\n", pv.SenderName)
	}
	b.WriteString("Atenção: a autoria não é verificada; qualquer pessoa com o seu endereço público pode ter criado esta mensagem.\n")
	if pv.Exists {
		fmt.Fprintf(&b, "Já existe %q neste destino; gravar substitui o valor (o antigo fica no histórico).\n", pv.Name)
	}
	return b.String()
}

// receiveInteractive diz se há alguém para perguntar; os testes trocam esta variável.
var receiveInteractive = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

func readLine() string {
	line, _ := stdinReader.ReadString('\n')
	return line
}

// ---------- Render ----------
