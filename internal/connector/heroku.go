package connector

import (
	"context"
	"net/url"
)

type heroku struct{ a *api }

func NewHeroku(base string) Connector {
	return &heroku{newAPI(base, map[string]string{"Accept": "application/vnd.heroku+json; version=3"})}
}

func (heroku) Info() Info {
	return Info{ID: "heroku", Name: "Heroku", Caps: Caps{true, true},
		Description:   "Config vars dos apps Heroku.",
		DescriptionEN: "Config vars of Heroku apps.",
		TokenURL:      "https://dashboard.heroku.com/account/applications",
		TokenHelp:     "Em Account settings → Applications, crie uma Authorization (ou use `heroku authorizations:create`)."}
}

func (h *heroku) Services(ctx context.Context, tok string) ([]Service, error) {
	var apps []struct {
		ID, Name string
		Team     *struct{ Name string } `json:"team"`
	}
	if err := h.a.do(ctx, tok, "GET", "/apps", nil, &apps); err != nil {
		return nil, err
	}
	out := make([]Service, 0, len(apps))
	for _, a := range apps {
		ws := "Pessoal"
		if a.Team != nil && a.Team.Name != "" {
			ws = a.Team.Name
		}
		out = append(out, Service{ID: a.ID, Name: a.Name, Type: "app", Workspace: ws, Env: a.Name})
	}
	return out, nil
}

func (h *heroku) GetVars(ctx context.Context, tok string, s Service) (map[string]string, error) {
	out := map[string]string{}
	err := h.a.do(ctx, tok, "GET", "/apps/"+url.PathEscape(s.ID)+"/config-vars", nil, &out)
	return out, err
}

func (h *heroku) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	if len(vars) == 0 {
		return nil
	}
	return h.a.do(ctx, tok, "PATCH", "/apps/"+url.PathEscape(s.ID)+"/config-vars", vars, nil)
}
