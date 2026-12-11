package renderimport

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// Line is the outcome for one service.
type Line struct {
	Project   string `json:"project"`
	Service   string `json:"service"`
	Workspace string `json:"workspace"`
	Count     int    `json:"count"`
	Skipped   int    `json:"skipped"`
	Conflicts int    `json:"conflicts,omitempty"` // variáveis que já existiam com valor diferente e foram mantidas
	Error     string `json:"error,omitempty"`
}

type Report struct {
	Results []Line   `json:"results"`
	Errors  []string `json:"errors"`
}

// All imports every service reachable by the stored Render keys, mirroring the
// Render dashboard layout. Environments imported earlier are moved, not duplicated.
// Nothing is changed on Render.
func All(ctx context.Context, v *vault.Vault, opt vault.VarImportOptions) (*Report, error) {
	keyOf := map[string]string{}
	var keys []render.Keyed
	_ = v.View(func(d *vault.Data) error {
		for _, k := range d.Settings.RenderKeys {
			keys = append(keys, render.Keyed{Label: k.Label, Key: k.Key})
			keyOf[k.Label] = k.Key
		}
		return nil
	})
	if len(keys) == 0 {
		return nil, errors.New("configure a API key do Render primeiro")
	}
	svcs, listErrs := render.AllServices(ctx, keys)
	slots := Layout(svcs)

	type fetched struct {
		svc    render.KeyedService
		remote map[string]string
		err    error
	}
	results := make([]fetched, len(svcs))
	sem := make(chan struct{}, 5) // be gentle with Render's rate limit
	var wg sync.WaitGroup
	for i, svc := range svcs {
		wg.Add(1)
		go func(i int, svc render.KeyedService) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			remote, err := render.New(keyOf[svc.KeyLabel]).EnvVars(ctx, svc.ID)
			results[i] = fetched{svc, remote, err}
		}(i, svc)
	}
	wg.Wait()

	lines := make([]Line, 0, len(results))
	err := v.Update(func(d *vault.Data) error {
		for i, f := range results {
			ln := Line{Service: f.svc.Name, Workspace: f.svc.OwnerName}
			if f.err != nil {
				ln.Error = f.err.Error()
				lines = append(lines, ln)
				continue
			}
			name, envName := slots[i].Project, slots[i].Env
			if p, ok := d.Projects[name]; ok {
				if e, ok := p.Envs[envName]; ok && e.RenderServiceID != "" && e.RenderServiceID != f.svc.ID {
					envName = SafeName(envName + "-" + f.svc.ID[max(0, len(f.svc.ID)-5):]) // same name, different service
				}
			}
			// Move an env imported earlier (e.g. one project per service) instead of duplicating it.
			var old *vault.Env
			oldP, oldE := "", ""
			for pn, p := range d.Projects {
				for en, e := range p.Envs {
					if e.RenderServiceID == f.svc.ID {
						old, oldP, oldE = e, pn, en
					}
				}
			}
			if old != nil && (oldP != name || oldE != envName) {
				if _, err := d.EnsureProject(name); err != nil {
					ln.Error = err.Error()
					lines = append(lines, ln)
					continue
				}
				if _, taken := d.Projects[name].Envs[envName]; !taken {
					d.Projects[name].Envs[envName] = old
					delete(d.Projects[oldP].Envs, oldE)
					if op := d.Projects[oldP]; len(op.Envs) == 0 && len(op.Secrets) == 0 && op.Notes == "" {
						delete(d.Projects, oldP)
					}
					d.Log("render.move", oldP+"/"+oldE+" → "+name+"/"+envName)
				}
			}
			e, err := d.EnsureEnv(name, envName)
			if err != nil {
				ln.Error = err.Error()
				lines = append(lines, ln)
				continue
			}
			e.RenderServiceID, e.RenderWorkspace, e.RenderKeyLabel = f.svc.ID, f.svc.OwnerName, f.svc.KeyLabel
			d.Projects[name].Group = slots[i].Group
			for k, val := range f.remote {
				switch res, err := d.ImportVar(name, envName, k, val, opt); {
				case err != nil:
					ln.Skipped++
				case res == vault.VarKept:
					ln.Skipped++
					ln.Conflicts++
				default:
					ln.Count++
				}
			}
			ln.Project = name + " / " + envName
			lines = append(lines, ln)
		}
		d.Log("render.import-all", fmt.Sprintf("%d serviços", len(lines)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	errs := []string{}
	for _, e := range listErrs {
		errs = append(errs, e.Error())
	}
	return &Report{Results: lines, Errors: errs}, nil
}
