package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/connimport"
	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

func cmdConnector(v *vault.Vault, args []string) error {
	if len(args) == 0 {
		return errors.New("uso: ferrolho connector list|enable|disable|token|token-rm|services|import-all|link|diff|pull|push")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	sub, rest := args[0], args[1:]
	need := func(n int, usage string) error {
		if len(rest) < n {
			return errors.New("uso: ferrolho connector " + usage)
		}
		return nil
	}
	known := func(id string) error {
		if _, ok := connector.Get(id); !ok {
			return fmt.Errorf("conector %q desconhecido (veja: ferrolho connector list)", id)
		}
		return nil
	}
	switch sub {
	case "list":
		return v.View(func(d *vault.Data) error {
			fmt.Printf("%-13s %-26s %-8s %-7s %s\n", "ID", "NOME", "ESTADO", "LER?", "CONTAS")
			fmt.Printf("%-13s %-26s %-8s %-7s %s\n", "render", "Render", map[bool]string{true: "ativo", false: "off"}[d.ConnectorEnabled("render")], "sim", "(ferrolho render key)")
			for _, c := range connector.Registry() {
				i := c.Info()
				var labels []string
				if cfg := d.Settings.Connectors[i.ID]; cfg != nil {
					for _, a := range cfg.Accounts {
						labels = append(labels, a.Label)
					}
				}
				fmt.Printf("%-13s %-26s %-8s %-7s %s\n", i.ID, i.Name, map[bool]string{true: "ativo", false: "off"}[d.ConnectorEnabled(i.ID)], map[bool]string{true: "sim", false: "só enviar"}[i.Caps.Read], strings.Join(labels, ", "))
			}
			return nil
		})
	case "enable", "disable":
		if err := need(1, sub+" ID"); err != nil {
			return err
		}
		if rest[0] != "render" {
			if err := known(rest[0]); err != nil {
				return err
			}
		}
		return v.Update(func(d *vault.Data) error { d.SetConnectorEnabled(rest[0], sub == "enable"); return nil })
	case "token":
		if err := need(1, "token ID [ROTULO]"); err != nil {
			return err
		}
		if err := known(rest[0]); err != nil {
			return err
		}
		label := "default"
		if len(rest) > 1 {
			label = rest[1]
		}
		info, _ := connector.Get(rest[0])
		fmt.Fprintln(os.Stderr, "Crie o token em:", info.Info().TokenURL, "\n"+info.Info().TokenHelp)
		tok, err := readPassword("Token (" + label + "): ")
		if err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error {
			if err := d.SetConnectorAccount(rest[0], label, tok); err != nil {
				return err
			}
			d.SetConnectorEnabled(rest[0], true)
			return nil
		})
	case "token-rm":
		if err := need(2, "token-rm ID ROTULO"); err != nil {
			return err
		}
		return v.Update(func(d *vault.Data) error { return d.DeleteConnectorAccount(rest[0], rest[1]) })
	case "services":
		if err := need(1, "services ID"); err != nil {
			return err
		}
		svcs, warns, err := connimport.ListServices(ctx, v, rest[0])
		for _, w := range warns {
			fmt.Fprintln(os.Stderr, "aviso:", w)
		}
		if err != nil {
			return err
		}
		for _, s := range svcs {
			fmt.Printf("%-24s %-14s %-40s %s\n", s.Workspace, s.Account, s.Name, s.ID)
		}
		return nil
	case "import-all":
		if err := need(1, "import-all ID"); err != nil {
			return err
		}
		opt, err := varImportOptions(rest[1:])
		if err != nil {
			return err
		}
		rep, err := connimport.All(ctx, v, rest[0], opt)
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
			if l.Conflicts > 0 {
				extra += fmt.Sprintf(" — %d já existiam com valor diferente e foram mantidas (use --on-conflict update para trocar)", l.Conflicts)
			}
			fmt.Printf("✓ %-50s %d variáveis%s\n", l.Project, l.Count, extra)
		}
		return nil
	case "link":
		if err := need(3, "link PROJETO/AMBIENTE ID SERVICO"); err != nil {
			return err
		}
		p, e, err := needEnv(rest[0])
		if err != nil {
			return err
		}
		svcs, _, err := connimport.ListServices(ctx, v, rest[1])
		if err != nil {
			return err
		}
		var match []connimport.Tagged
		for _, s := range svcs {
			if s.ID == rest[2] || s.Name == rest[2] || s.Workspace+"/"+s.Name == rest[2] {
				match = append(match, s)
			}
		}
		if len(match) != 1 {
			return fmt.Errorf("serviço %q: %d correspondências (veja: ferrolho connector services %s)", rest[2], len(match), rest[1])
		}
		m := match[0]
		return v.Update(func(d *vault.Data) error {
			en, err := d.EnsureEnv(p, e)
			if err != nil {
				return err
			}
			en.Link = &vault.Link{Connector: rest[1], ServiceID: m.ID, Account: m.Account, Name: m.Name, Workspace: m.Workspace}
			d.Log("connector.link", p+"/"+e+" → "+rest[1]+"/"+m.Name)
			fmt.Printf("%s/%s ligado a %s / %s\n", p, e, m.Workspace, m.Name)
			return nil
		})
	case "diff", "pull", "push":
		if err := need(1, sub+" PROJETO/AMBIENTE"); err != nil {
			return err
		}
		p, e, err := needEnv(rest[0])
		if err != nil {
			return err
		}
		var t *connimport.Target
		if err := v.View(func(d *vault.Data) (err error) { t, err = connimport.Resolve(d, p, e); return }); err != nil {
			return err
		}
		var remote map[string]string
		if sub != "push" || t.Conn.Info().Caps.Read {
			if remote, err = t.Conn.GetVars(ctx, t.Token, t.Service); err != nil {
				return err
			}
		}
		switch sub {
		case "diff":
			printDiffLabel(render.Compare(t.Local, remote), "existe só no destino; não será apagada")
		case "pull":
			return v.Update(func(d *vault.Data) error {
				for k, val := range remote {
					if err := d.SetVar(p, e, k, val); err != nil {
						return err
					}
				}
				d.Log("connector.pull", fmt.Sprintf("%s/%s (%d variáveis)", p, e, len(remote)))
				fmt.Printf("%d variáveis trazidas\n", len(remote))
				return nil
			})
		case "push":
			fmt.Printf("Destino: %s · %s (%s)\n", t.Conn.Info().Name, t.Link.Name, t.Link.Workspace)
			if remote != nil {
				printDiffLabel(render.Compare(t.Local, remote), "existe só no destino; não será apagada")
			} else {
				fmt.Printf("Serão enviadas %d variáveis (a plataforma não permite comparar).\n", len(t.Local))
			}
			fmt.Fprintln(os.Stderr, "O envio só adiciona/altera variáveis; nada é apagado no destino.")
			if !(len(rest) > 1 && rest[1] == "--yes") && !confirm("Enviar?") {
				return errors.New("cancelado")
			}
			if err := t.Conn.SetVars(ctx, t.Token, t.Service, t.Local); err != nil {
				return err
			}
			_ = v.Update(func(d *vault.Data) error {
				d.Log("connector.push", fmt.Sprintf("%s/%s → %s (%d variáveis)", p, e, t.Link.Connector, len(t.Local)))
				return nil
			})
			fmt.Println("Enviado.")
		}
		return nil
	}
	return fmt.Errorf("subcomando desconhecido %q", sub)
}

// ---------- send / receive ----------
