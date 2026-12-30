package connector

import "context"

type railway struct{ a *api }

func NewRailway(base string) Connector { return &railway{newAPI(base, nil)} }

func (railway) Info() Info {
	return Info{ID: "railway", Name: "Railway", Caps: Caps{true, true},
		Description:   "Variáveis dos serviços Railway, por ambiente.",
		DescriptionEN: "Variables of Railway services, per environment.",
		TokenURL:      "https://railway.com/account/tokens",
		TokenHelp:     "Crie um Account token (ou Workspace token) para enxergar todos os projetos. Um token de projeto só enxerga aquele projeto."}
}

func (r *railway) Services(ctx context.Context, tok string) ([]Service, error) {
	var d struct {
		Projects struct {
			Edges []struct {
				Node struct {
					ID, Name     string
					Environments struct {
						Edges []struct{ Node struct{ ID, Name string } } `json:"edges"`
					} `json:"environments"`
					Services struct {
						Edges []struct{ Node struct{ ID, Name string } } `json:"edges"`
					} `json:"services"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"projects"`
	}
	q := `query { projects { edges { node { id name environments { edges { node { id name } } } services { edges { node { id name } } } } } } }`
	if err := r.a.gql(ctx, tok, q, nil, &d); err != nil {
		return nil, err
	}
	var out []Service
	for _, pe := range d.Projects.Edges {
		p := pe.Node
		multi := len(p.Environments.Edges) > 1
		for _, ee := range p.Environments.Edges {
			for _, se := range p.Services.Edges {
				name := se.Node.Name
				if multi {
					name += " - " + ee.Node.Name
				}
				out = append(out, Service{ID: p.ID + "|" + ee.Node.ID + "|" + se.Node.ID, Name: p.Name + " / " + name, Type: "service", Workspace: "Railway", Project: p.Name, Env: name})
			}
		}
	}
	return out, nil
}

func (r *railway) GetVars(ctx context.Context, tok string, s Service) (map[string]string, error) {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return nil, err
	}
	var d struct {
		Variables map[string]string `json:"variables"`
	}
	q := `query($p:String!,$e:String!,$s:String){ variables(projectId:$p, environmentId:$e, serviceId:$s) }`
	if err := r.a.gql(ctx, tok, q, map[string]any{"p": p[0], "e": p[1], "s": p[2]}, &d); err != nil {
		return nil, err
	}
	if d.Variables == nil {
		d.Variables = map[string]string{}
	}
	return d.Variables, nil
}

func (r *railway) SetVars(ctx context.Context, tok string, s Service, vars map[string]string) error {
	p, err := splitID(s.ID, 3)
	if err != nil {
		return err
	}
	if len(vars) == 0 {
		return nil
	}
	q := `mutation($i: VariableCollectionUpsertInput!){ variableCollectionUpsert(input:$i) }`
	return r.a.gql(ctx, tok, q, map[string]any{"i": map[string]any{"projectId": p[0], "environmentId": p[1], "serviceId": p[2], "variables": vars}}, nil)
}
