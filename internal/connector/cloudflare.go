package connector

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type cfPages struct{ a *api }

func NewCloudflarePages(base string) Connector { return &cfPages{newAPI(base, nil)} }

func (cfPages) Info() Info {
	return Info{ID: "cloudflare", Name: "Cloudflare Pages", Caps: Caps{true, true},
		Description:   "Variáveis dos projetos Cloudflare Pages (production e preview). Workers têm só secrets (não suportado).",
		DescriptionEN: "Variables of Cloudflare Pages projects (production and preview). Workers only have secrets (not supported).",
		TokenURL:      "https://dash.cloudflare.com/profile/api-tokens",
		TokenHelp:     "Crie um API Token com permissão Account → Cloudflare Pages → Edit. Variáveis do tipo secret não podem ser lidas de volta."}
}

type cfResp struct {
	Result json.RawMessage `json:"result"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
	Success bool `json:"success"`
}

func (c *cfPages) call(ctx context.Context, tok, method, path string, body any, out any) error {
	var r cfResp
	if err := c.a.do(ctx, tok, method, path, body, &r); err != nil {
		return err
	}
	if !r.Success && len(r.Errors) > 0 {
		return fmt.Errorf("%s", r.Errors[0].Message)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(r.Result, out)
}

func (c *cfPages) Services(ctx context.Context, tok string) ([]Service, error) {
	var accts []struct{ ID, Name string }
	if err := c.call(ctx, tok, "GET", "/accounts", nil, &accts); err != nil {
		return nil, err
	}
	var out []Service
	for _, a := range accts {
		var projs []struct{ Name string }
		if err := c.call(ctx, tok, "GET", "/accounts/"+url.PathEscape(a.ID)+"/pages/projects?per_page=100", nil, &projs); err != nil {
			continue
		}
		for _, p := range projs {
			for _, t := range []string{"production", "preview"} {
				out = append(out, Service{ID: a.ID + "|" + p.Name + "|" + t, Name: p.Name + " · " + t, Type: "pages", Workspace: a.Name, Project: p.Name, Env: t})
			}
		}
	}
	return out, nil
}

func (c *cfPages) GetVars(ctx context.Context, tok string, s Service) (map[string]string, error) {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return nil, err
	}
	var r struct {
		DC map[string]struct {
			Env map[string]struct{ Type, Value string } `json:"env_vars"`
		} `json:"deployment_configs"`
	}
	if err := c.call(ctx, tok, "GET", "/accounts/"+url.PathEscape(p[0])+"/pages/projects/"+url.PathEscape(p[1]), nil, &r); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for k, v := range r.DC[p[2]].Env {
		if v.Type == "plain_text" {
			out[k] = v.Value
		}
	}
	return out, nil
}

func (c *cfPages) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return err
	}
	if len(vars) == 0 {
		return nil
	}
	env := map[string]any{}
	for k, v := range vars {
		env[k] = map[string]string{"type": "plain_text", "value": v}
	}
	body := map[string]any{"deployment_configs": map[string]any{p[2]: map[string]any{"env_vars": env}}}
	return c.call(ctx, tok, "PATCH", "/accounts/"+url.PathEscape(p[0])+"/pages/projects/"+url.PathEscape(p[1]), body, nil)
}
