package connector

import "context"

type fly struct{ a *api }

func NewFly(base string) Connector { return &fly{newAPI(base, nil)} }

func (fly) Info() Info {
	return Info{ID: "fly", Name: "Fly.io", Caps: Caps{false, true},
		Description:   "Secrets dos apps Fly.io. A Fly nunca devolve os valores: o Ferrolho só consegue enviar.",
		DescriptionEN: "Secrets of Fly.io apps. Fly never returns the values: Ferrolho can only send them.",
		TokenURL:      "https://fly.io/user/personal_access_tokens",
		TokenHelp:     "Crie um Personal Access Token (ou `fly tokens create org`). Enviar secrets reinicia as máquinas do app."}
}

func (f *fly) Services(ctx context.Context, tok string) ([]Service, error) {
	var d struct {
		Apps struct {
			Nodes []struct {
				ID, Name     string
				Organization struct{ Slug, Name string } `json:"organization"`
			} `json:"nodes"`
		} `json:"apps"`
	}
	if err := f.a.gql(ctx, tok, `query { apps { nodes { id name organization { slug name } } } }`, nil, &d); err != nil {
		return nil, err
	}
	var out []Service
	for _, a := range d.Apps.Nodes {
		ws := a.Organization.Name
		if ws == "" {
			ws = a.Organization.Slug
		}
		out = append(out, Service{ID: a.Name, Name: a.Name, Type: "app", Workspace: ws, Env: a.Name})
	}
	return out, nil
}

func (f *fly) GetVars(context.Context, string, Service) (map[string]string, error) {
	return nil, ErrWriteOnly
}

func (f *fly) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	if len(vars) == 0 {
		return nil
	}
	var secrets []map[string]string
	for _, k := range sortedKeys(vars) {
		secrets = append(secrets, map[string]string{"key": k, "value": vars[k]})
	}
	q := `mutation($input: SetSecretsInput!) { setSecrets(input: $input) { release { id } } }`
	return f.a.gql(ctx, tok, q, map[string]any{"input": map[string]any{"appId": s.ID, "secrets": secrets, "replaceAll": false}}, nil)
}
