package connector

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type digitalocean struct{ a *api }

func NewDigitalOcean(base string) Connector { return &digitalocean{newAPI(base, nil)} }

func (digitalocean) Info() Info {
	return Info{ID: "digitalocean", Name: "DigitalOcean App Platform", Caps: Caps{true, true},
		Description:   "Variáveis dos apps (e componentes) do App Platform.",
		DescriptionEN: "Variables of App Platform apps (and components).",
		TokenURL:      "https://cloud.digitalocean.com/account/api/tokens",
		TokenHelp:     "Crie um Personal Access Token com escopo de leitura e escrita em Apps. Variáveis do tipo SECRET não podem ser lidas de volta, e enviar variáveis dispara um novo deploy do app."}
}

var doKinds = []string{"services", "workers", "jobs", "static_sites", "functions"}

type doApp struct {
	ID   string
	Spec map[string]any `json:"spec"`
}

func (d *digitalocean) Services(ctx context.Context, tok string) ([]Service, error) {
	var out []Service
	for page := 1; page <= 20; page++ {
		var r struct{ Apps []doApp }
		if err := d.a.do(ctx, tok, "GET", fmt.Sprintf("/apps?per_page=100&page=%d", page), nil, &r); err != nil {
			return nil, err
		}
		for _, app := range r.Apps {
			name, _ := app.Spec["name"].(string)
			out = append(out, Service{ID: app.ID + "|app|", Name: name, Type: "app", Workspace: "DigitalOcean", Project: name, Env: "(app)"})
			for _, kind := range doKinds {
				list, _ := app.Spec[kind].([]any)
				for _, it := range list {
					m, _ := it.(map[string]any)
					cn, _ := m["name"].(string)
					if cn != "" {
						out = append(out, Service{ID: app.ID + "|" + kind + "|" + cn, Name: name + " / " + cn, Type: strings.TrimSuffix(kind, "s"), Workspace: "DigitalOcean", Project: name, Env: cn})
					}
				}
			}
		}
		if len(r.Apps) < 100 {
			break
		}
	}
	return out, nil
}

// envList returns the env var list for the selected component, and a setter for it.
func doEnvs(spec map[string]any, kind, name string) ([]any, func([]any)) {
	if kind == "app" {
		l, _ := spec["envs"].([]any)
		return l, func(n []any) { spec["envs"] = n }
	}
	list, _ := spec[kind].([]any)
	for _, it := range list {
		m, _ := it.(map[string]any)
		if m["name"] == name {
			l, _ := m["envs"].([]any)
			return l, func(n []any) { m["envs"] = n }
		}
	}
	return nil, func([]any) {}
}

func (d *digitalocean) loadSpec(ctx context.Context, tok, id string) (map[string]any, error) {
	var r struct {
		App doApp `json:"app"`
	}
	if err := d.a.do(ctx, tok, "GET", "/apps/"+url.PathEscape(id), nil, &r); err != nil {
		return nil, err
	}
	return r.App.Spec, nil
}

func (d *digitalocean) GetVars(ctx context.Context, tok string, s Service) (map[string]string, error) {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return nil, err
	}
	spec, err := d.loadSpec(ctx, tok, p[0])
	if err != nil {
		return nil, err
	}
	envs, _ := doEnvs(spec, p[1], p[2])
	out := map[string]string{}
	for _, e := range envs {
		m, _ := e.(map[string]any)
		k, _ := m["key"].(string)
		v, _ := m["value"].(string)
		if k != "" && m["type"] != "SECRET" && !strings.HasPrefix(v, "EV[") {
			out[k] = v
		}
	}
	return out, nil
}

func (d *digitalocean) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return err
	}
	if len(vars) == 0 {
		return nil
	}
	spec, err := d.loadSpec(ctx, tok, p[0])
	if err != nil {
		return err
	}
	envs, set := doEnvs(spec, p[1], p[2])
	done := map[string]bool{}
	for _, e := range envs {
		m, _ := e.(map[string]any)
		k, _ := m["key"].(string)
		if nv, ok := vars[k]; ok && m["type"] != "SECRET" {
			m["value"] = nv
			done[k] = true
		}
	}
	for _, k := range sortedKeys(vars) {
		if !done[k] {
			envs = append(envs, map[string]any{"key": k, "value": vars[k], "scope": "RUN_AND_BUILD_TIME", "type": "GENERAL"})
		}
	}
	set(envs)
	return d.a.do(ctx, tok, "PUT", "/apps/"+url.PathEscape(p[0]), map[string]any{"spec": spec}, nil)
}
