package connector

import (
	"context"
	"errors"
	"fmt"
	"net/url"
)

type netlify struct{ a *api }

func NewNetlify(base string) Connector { return &netlify{newAPI(base, nil)} }

func (netlify) Info() Info {
	return Info{ID: "netlify", Name: "Netlify", Caps: Caps{true, true},
		Description:   "Variáveis de ambiente dos sites Netlify.",
		DescriptionEN: "Environment variables of Netlify sites.",
		TokenURL:      "https://app.netlify.com/user/applications#personal-access-tokens",
		TokenHelp:     "Crie um Personal Access Token. Variáveis marcadas como secretas no Netlify não podem ser lidas de volta."}
}

func (n *netlify) Services(ctx context.Context, tok string) ([]Service, error) {
	var accts []struct{ ID, Slug, Name string }
	if err := n.a.do(ctx, tok, "GET", "/accounts", nil, &accts); err != nil {
		return nil, err
	}
	bySlug := map[string]string{}
	for _, a := range accts {
		bySlug[a.Slug] = a.ID
	}
	var out []Service
	for page := 1; page <= 50; page++ {
		var sites []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			AccountSlug string `json:"account_slug"`
			AccountName string `json:"account_name"`
		}
		if err := n.a.do(ctx, tok, "GET", fmt.Sprintf("/sites?per_page=100&page=%d", page), nil, &sites); err != nil {
			return nil, err
		}
		for _, s := range sites {
			aid := bySlug[s.AccountSlug]
			if aid == "" {
				aid = s.AccountSlug
			}
			out = append(out, Service{ID: aid + "|" + s.ID, Name: s.Name, Type: "site", Workspace: s.AccountName, Env: s.Name})
		}
		if len(sites) < 100 {
			break
		}
	}
	return out, nil
}

type nlVar struct {
	Key    string `json:"key"`
	Scopes []string
	Values []struct {
		Value   string `json:"value"`
		Context string `json:"context"`
	} `json:"values"`
}

func (n *netlify) GetVars(ctx context.Context, tok string, s Service) (map[string]string, error) {
	p, err := splitID(s.ID, 2)
	if err != nil {
		return nil, err
	}
	var vars []nlVar
	if err := n.a.do(ctx, tok, "GET", "/accounts/"+url.PathEscape(p[0])+"/env?site_id="+url.QueryEscape(p[1]), nil, &vars); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, v := range vars {
		val, found := "", false
		for _, x := range v.Values {
			if x.Context == "production" {
				val, found = x.Value, true
			} else if x.Context == "all" && !found {
				val, found = x.Value, true
			}
		}
		if found && val != "" {
			out[v.Key] = val
		}
	}
	return out, nil
}

func (n *netlify) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	p, err := splitID(s.ID, 2)
	if err != nil {
		return err
	}
	base := "/accounts/" + url.PathEscape(p[0]) + "/env"
	site := "?site_id=" + url.QueryEscape(p[1])
	for _, k := range sortedKeys(vars) {
		item := map[string]any{"key": k, "scopes": []string{"builds", "functions", "runtime"}, "values": []map[string]string{{"context": "all", "value": vars[k]}}}
		err := n.a.do(ctx, tok, "PUT", base+"/"+url.PathEscape(k)+site, item, nil)
		var se *StatusError
		if errors.As(err, &se) && se.Status == 404 {
			err = n.a.do(ctx, tok, "POST", base+site, []any{item}, nil)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}
	return nil
}
