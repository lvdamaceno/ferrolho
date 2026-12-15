package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/renderimport"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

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
		opt, err := varImportOptions(rest)
		if err != nil {
			return err
		}
		rep, err := renderimport.All(ctx, v, opt)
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

func printDiff(d render.Diff) { printDiffLabel(d, "será removida do Render") }

func printDiffLabel(d render.Diff, removed string) {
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
	show("-", removed, d.Removed)
}

// ---------- security, trash, health, import-from, totp ----------
