// Package connimport imports and syncs variables between the vault and the
// hosting connectors (everything except Render, which has its own package).
package connimport

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

const NoProject = "Sem projeto"

var bad = regexp.MustCompile(`[^\p{L}\p{N}._ -]`)

func safe(s, fallback string) string {
	s = strings.TrimLeft(bad.ReplaceAllString(s, "-"), " ._-")
	if r := []rune(s); len(r) > 64 {
		s = strings.TrimRight(string(r[:64]), " ._-")
	}
	if s == "" {
		return fallback
	}
	return s
}

// Tagged is a service plus the account label whose token reaches it.
type Tagged struct {
	connector.Service
	Account string `json:"account"`
}

// Accounts returns the stored tokens of an enabled connector.
func accounts(d *vault.Data, id string) []vault.ConnectorAccount {
	c := d.Settings.Connectors[id]
	if c == nil || !c.Enabled {
		return nil
	}
	return append([]vault.ConnectorAccount(nil), c.Accounts...)
}

// ListServices lists services across all accounts of a connector.
func ListServices(ctx context.Context, v *vault.Vault, id string) ([]Tagged, []string, error) {
	conn, ok := connector.Get(id)
	if !ok {
		return nil, nil, fmt.Errorf("conector desconhecido: %s", id)
	}
	var accts []vault.ConnectorAccount
	_ = v.View(func(d *vault.Data) error { accts = accounts(d, id); return nil })
	if len(accts) == 0 {
		return nil, nil, errors.New("conector desligado ou sem token: ative-o e adicione um token")
	}
	var out []Tagged
	var warns []string
	seen := map[string]bool{}
	for _, a := range accts {
		svcs, err := conn.Services(ctx, a.Token)
		if err != nil {
			warns = append(warns, a.Label+": "+err.Error())
			continue
		}
		for _, s := range svcs {
			if seen[s.ID] {
				continue
			}
			seen[s.ID] = true
			out = append(out, Tagged{s, a.Label})
		}
	}
	if len(out) == 0 && len(warns) > 0 {
		return nil, warns, errors.New(warns[0])
	}
	return out, warns, nil
}

// Line is one row of an import report.
type Line struct {
	Service   string `json:"service"`
	Project   string `json:"project"`
	Count     int    `json:"count"`
	Skipped   int    `json:"skipped"`
	Conflicts int    `json:"conflicts,omitempty"` // variáveis que já existiam com valor diferente e foram mantidas
	Error     string `json:"error,omitempty"`
}

type Report struct {
	Results []Line   `json:"results"`
	Errors  []string `json:"errors"`
}

// Slot decides where a service lives: Group > Project > Env.
func Slot(c connector.Info, s connector.Service, account string) (group, project, env string) {
	ws := s.Workspace
	if ws == "" {
		ws = account
	}
	group = c.Name + " · " + ws
	project = NoProject
	if s.Project != "" {
		project = safe(s.Project, NoProject)
	}
	env = safe(s.Env, "servico")
	return
}

// All imports every service of the connector (read-capable connectors only).
func All(ctx context.Context, v *vault.Vault, id string, opt vault.VarImportOptions) (*Report, error) {
	conn, ok := connector.Get(id)
	if !ok {
		return nil, fmt.Errorf("conector desconhecido: %s", id)
	}
	info := conn.Info()
	if !info.Caps.Read {
		return nil, fmt.Errorf("%s não permite ler valores; use-o apenas para enviar (push)", info.Name)
	}
	svcs, warns, err := ListServices(ctx, v, id)
	if err != nil {
		return nil, err
	}
	tokens := map[string]string{}
	_ = v.View(func(d *vault.Data) error {
		for _, a := range accounts(d, id) {
			tokens[a.Label] = a.Token
		}
		return nil
	})
	type fetched struct {
		vars map[string]string
		err  error
	}
	res := make([]fetched, len(svcs))
	sem := make(chan struct{}, 5)
	var wg sync.WaitGroup
	for i, s := range svcs {
		wg.Add(1)
		go func(i int, s Tagged) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			vars, err := conn.GetVars(ctx, tokens[s.Account], s.Service)
			res[i] = fetched{vars, err}
		}(i, s)
	}
	wg.Wait()

	rep := &Report{Errors: warns}
	err = v.Update(func(d *vault.Data) error {
		for i, f := range res {
			s := svcs[i]
			group, project, env := Slot(info, s.Service, s.Account)
			ln := Line{Service: s.Name, Project: project + "/" + env}
			if f.err != nil {
				ln.Error = f.err.Error()
				rep.Results = append(rep.Results, ln)
				continue
			}
			// Same slot already used by a different service: disambiguate.
			if p, ok := d.Projects[project]; ok {
				if e, ok := p.Envs[env]; ok && e.Link != nil && e.Link.ServiceID != s.ID {
					env = safe(env+"-"+s.ID[max(0, len(s.ID)-5):], env)
				}
			}
			e, err := d.EnsureEnv(project, env)
			if err != nil {
				ln.Error = err.Error()
				rep.Results = append(rep.Results, ln)
				continue
			}
			e.Link = &vault.Link{Connector: id, ServiceID: s.ID, Account: s.Account, Name: s.Name, Workspace: s.Workspace}
			d.Projects[project].Group = group
			for k, val := range f.vars {
				switch res, err := d.ImportVar(project, env, k, val, opt); {
				case err != nil:
					ln.Skipped++
				case res == vault.VarKept:
					ln.Skipped++
					ln.Conflicts++
				default:
					ln.Count++
				}
			}
			rep.Results = append(rep.Results, ln)
		}
		d.Log("connector.import", fmt.Sprintf("%s (%d serviços)", id, len(rep.Results)))
		return nil
	})
	return rep, err
}

// Target is everything needed to sync one linked environment.
type Target struct {
	Conn    connector.Connector
	Token   string
	Service connector.Service
	Link    vault.Link
	Local   map[string]string
}

// Resolve finds the link of project/env and the token that reaches it.
func Resolve(d *vault.Data, project, env string) (*Target, error) {
	e, err := d.Env(project, env)
	if err != nil {
		return nil, err
	}
	if e.Link == nil {
		return nil, errors.New("ambiente não ligado a nenhum serviço")
	}
	conn, ok := connector.Get(e.Link.Connector)
	if !ok {
		return nil, fmt.Errorf("conector desconhecido: %s", e.Link.Connector)
	}
	if !d.ConnectorEnabled(e.Link.Connector) {
		return nil, fmt.Errorf("o conector %s está desligado", conn.Info().Name)
	}
	tok := ""
	for _, a := range accounts(d, e.Link.Connector) {
		if a.Label == e.Link.Account {
			tok = a.Token
		}
	}
	if tok == "" {
		return nil, errors.New("o token desta conta não existe mais; adicione-o de novo no conector")
	}
	local := map[string]string{}
	for k, s := range e.Vars {
		local[k] = s.Value
	}
	return &Target{conn, tok, connector.Service{ID: e.Link.ServiceID, Name: e.Link.Name, Workspace: e.Link.Workspace}, *e.Link, local}, nil
}
