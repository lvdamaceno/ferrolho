package web

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/connimport"
	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// ---- hosting connectors ----

type connOut struct {
	connector.Info
	Enabled  bool     `json:"enabled"`
	Accounts []string `json:"accounts"`
	Builtin  bool     `json:"builtin,omitempty"` // Render: configured in its own dialog
}

func (s *Server) connectorsList(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	out := []connOut{}
	_ = v.View(func(d *vault.Data) error {
		rn := connOut{Info: connector.Info{ID: "render", Name: "Render", Description: "Variáveis de ambiente dos serviços Render, com workspaces e projetos.",
			DescriptionEN: "Environment variables of Render services, with workspaces and projects.",
			TokenURL:      "https://dashboard.render.com/u/settings?add-api-key", Caps: connector.Caps{Read: true, Write: true}},
			Enabled: d.ConnectorEnabled("render"), Accounts: []string{}, Builtin: true}
		for _, k := range d.Settings.RenderKeys {
			rn.Accounts = append(rn.Accounts, k.Label)
		}
		out = append(out, rn)
		for _, c := range connector.Registry() {
			i := c.Info()
			co := connOut{Info: i, Enabled: d.ConnectorEnabled(i.ID), Accounts: []string{}}
			if cfg := d.Settings.Connectors[i.ID]; cfg != nil {
				for _, a := range cfg.Accounts {
					co.Accounts = append(co.Accounts, a.Label)
				}
			}
			out = append(out, co)
		}
		return nil
	})
	writeJSON(w, out)
}

func knownConnector(id string) bool {
	if id == "render" {
		return true
	}
	_, ok := connector.Get(id)
	return ok
}

func (s *Server) connectorEnable(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		ID      string
		Enabled bool
	}
	if r.Method != "POST" || readJSON(r, &in) != nil || !knownConnector(in.ID) {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error { d.SetConnectorEnabled(in.ID, in.Enabled); return nil }))
}

func (s *Server) connectorAccount(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ ID, Label, Token string }
	if (r.Method != "POST" && r.Method != "DELETE") || readJSON(r, &in) != nil || in.ID == "render" || !knownConnector(in.ID) {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	if r.Method == "DELETE" {
		respond(w, v.Update(func(d *vault.Data) error { return d.DeleteConnectorAccount(in.ID, in.Label) }))
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		if err := d.SetConnectorAccount(in.ID, in.Label, in.Token); err != nil {
			return err
		}
		d.SetConnectorEnabled(in.ID, true)
		return nil
	}))
}

func (s *Server) connectorServices(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if id := r.URL.Query().Get("id"); connectorReady(v, id) {
		markEgress(r, id)
	}
	svcs, warns, err := connimport.ListServices(r.Context(), v, r.URL.Query().Get("id"))
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	if svcs == nil {
		svcs = []connimport.Tagged{}
	}
	writeJSON(w, map[string]any{"services": svcs, "errors": nz(warns)})
}

func (s *Server) connectorImportAll(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		ID         string
		OnConflict string `json:"on_conflict"`
	}
	if r.Method != "POST" || readJSON(r, &in) != nil || !validOnConflict(in.OnConflict) {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	if connectorReady(v, in.ID) {
		markEgress(r, in.ID)
	}
	rep, err := connimport.All(ctx, v, in.ID, vault.VarImportOptions{OnConflict: in.OnConflict})
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	if rep.Results == nil {
		rep.Results = []connimport.Line{}
	}
	rep.Errors = nz(rep.Errors)
	writeJSON(w, rep)
}

func (s *Server) connectorLink(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Project, Env, ID, ServiceID, Account, Name, Workspace string
	}
	if r.Method != "POST" || readJSON(r, &in) != nil || !knownConnector(in.ID) || in.ID == "render" {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		e, err := d.EnsureEnv(in.Project, in.Env)
		if err != nil {
			return err
		}
		e.Link = &vault.Link{Connector: in.ID, ServiceID: in.ServiceID, Account: in.Account, Name: in.Name, Workspace: in.Workspace}
		d.Log("connector.link", in.Project+"/"+in.Env+" → "+in.ID+"/"+in.Name)
		return nil
	}))
}

func (s *Server) target(v *vault.Vault, project, env string) (*connimport.Target, error) {
	var t *connimport.Target
	err := v.View(func(d *vault.Data) (err error) { t, err = connimport.Resolve(d, project, env); return })
	return t, err
}

func (s *Server) connectorDiff(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	t, err := s.target(v, r.URL.Query().Get("project"), r.URL.Query().Get("env"))
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	markEgress(r, t.Link.Connector)
	remote, err := t.Conn.GetVars(r.Context(), t.Token, t.Service)
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	d := render.Compare(t.Local, remote)
	writeJSON(w, map[string]any{"added": nz(d.Added), "changed": nz(d.Changed), "removed": nz(d.Removed)})
}

func (s *Server) connectorPull(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Project, Env string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	t, err := s.target(v, in.Project, in.Env)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	markEgress(r, t.Link.Connector)
	remote, err := t.Conn.GetVars(r.Context(), t.Token, t.Service)
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		for k, val := range remote {
			if err := d.SetVar(in.Project, in.Env, k, val); err != nil {
				return err
			}
		}
		d.Log("connector.pull", fmt.Sprintf("%s/%s (%d variáveis)", in.Project, in.Env, len(remote)))
		return nil
	}))
}

func (s *Server) connectorPush(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Project, Env string
		Confirm      bool
	}
	if r.Method != "POST" || readJSON(r, &in) != nil || !in.Confirm {
		jsonErr(w, 400, "confirmação necessária")
		return
	}
	t, err := s.target(v, in.Project, in.Env)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	markEgress(r, t.Link.Connector)
	if err := t.Conn.SetVars(r.Context(), t.Token, t.Service, t.Local); err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	_ = v.Update(func(d *vault.Data) error {
		d.Log("connector.push", fmt.Sprintf("%s/%s → %s (%d variáveis)", in.Project, in.Env, t.Link.Connector, len(t.Local)))
		return nil
	})
	writeJSON(w, map[string]bool{"ok": true})
}
