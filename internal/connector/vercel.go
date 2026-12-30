package connector

import (
	"context"
	"encoding/json"
	"net/url"
)

type vercel struct{ a *api }

func NewVercel(base string) Connector { return &vercel{newAPI(base, nil)} }

func (vercel) Info() Info {
	return Info{ID: "vercel", Name: "Vercel", Caps: Caps{true, true},
		Description:   "Variáveis de ambiente dos projetos Vercel (production e preview).",
		DescriptionEN: "Environment variables of Vercel projects (production and preview).",
		TokenURL:      "https://vercel.com/account/tokens",
		TokenHelp:     "Crie um Access Token. Escolha o escopo (conta pessoal ou time) e prazo de validade. Variáveis marcadas como 'sensitive' no Vercel não podem ser lidas de volta."}
}

func teamQ(team string) string {
	if team == "" {
		return ""
	}
	return "teamId=" + url.QueryEscape(team)
}

func (v *vercel) Services(ctx context.Context, tok string) ([]Service, error) {
	type scope struct{ id, name string }
	scopes := []scope{{"", "Pessoal"}}
	var teams struct {
		Teams []struct{ ID, Slug, Name string } `json:"teams"`
	}
	if err := v.a.do(ctx, tok, "GET", "/v2/teams", nil, &teams); err == nil {
		for _, t := range teams.Teams {
			n := t.Name
			if n == "" {
				n = t.Slug
			}
			scopes = append(scopes, scope{t.ID, n})
		}
	}
	var out []Service
	var firstErr error
	for _, sc := range scopes {
		until := ""
		for page := 0; page < 50; page++ {
			q := "limit=100"
			if sc.id != "" {
				q += "&" + teamQ(sc.id)
			}
			if until != "" {
				q += "&until=" + url.QueryEscape(until)
			}
			var r struct {
				Projects   []struct{ ID, Name string } `json:"projects"`
				Pagination struct {
					Next json.Number `json:"next"`
				} `json:"pagination"`
			}
			if err := v.a.do(ctx, tok, "GET", "/v9/projects?"+q, nil, &r); err != nil {
				if firstErr == nil {
					firstErr = err
				}
				break
			}
			for _, p := range r.Projects {
				for _, t := range []string{"production", "preview"} {
					out = append(out, Service{ID: sc.id + "|" + p.ID + "|" + t, Name: p.Name + " · " + t, Type: "project", Workspace: sc.name, Project: p.Name, Env: t})
				}
			}
			if r.Pagination.Next == "" {
				break
			}
			until = r.Pagination.Next.String()
		}
	}
	if len(out) == 0 && firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

func (v *vercel) GetVars(ctx context.Context, tok string, s Service) (map[string]string, error) {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return nil, err
	}
	q := "decrypt=true"
	if p[0] != "" {
		q += "&" + teamQ(p[0])
	}
	var r struct {
		Envs []struct {
			Key, Value string
			Target     json.RawMessage `json:"target"`
		} `json:"envs"`
	}
	if err := v.a.do(ctx, tok, "GET", "/v9/projects/"+url.PathEscape(p[1])+"/env?"+q, nil, &r); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, e := range r.Envs {
		var list []string
		if json.Unmarshal(e.Target, &list) != nil {
			var one string
			_ = json.Unmarshal(e.Target, &one)
			list = []string{one}
		}
		for _, t := range list {
			if t == p[2] && e.Value != "" {
				out[e.Key] = e.Value
			}
		}
	}
	return out, nil
}

func (v *vercel) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return err
	}
	q := "upsert=true"
	if p[0] != "" {
		q += "&" + teamQ(p[0])
	}
	var body []map[string]any
	for _, k := range sortedKeys(vars) {
		body = append(body, map[string]any{"key": k, "value": vars[k], "type": "encrypted", "target": []string{p[2]}})
	}
	if len(body) == 0 {
		return nil
	}
	return v.a.do(ctx, tok, "POST", "/v10/projects/"+url.PathEscape(p[1])+"/env?"+q, body, nil)
}
