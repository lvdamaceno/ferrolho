package web

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/renderimport"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// ---- Render integration ----

func (s *Server) renderClient(v *vault.Vault, label string) (*render.Client, error) {
	var key string
	err := v.View(func(d *vault.Data) (err error) { key, err = d.RenderKeyFor(label); return })
	if err != nil {
		return nil, errors.New("configure a API key do Render primeiro (⚙ Render)")
	}
	return render.New(key), nil
}

func (s *Server) renderKey(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method == "GET" {
		labels := []string{}
		_ = v.View(func(d *vault.Data) error {
			for _, k := range d.Settings.RenderKeys {
				labels = append(labels, k.Label)
			}
			return nil
		})
		writeJSON(w, map[string]any{"labels": labels})
		return
	}
	var in struct{ Label, Key string }
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	switch r.Method {
	case "POST":
		respond(w, v.Update(func(d *vault.Data) error { return d.SetRenderKey(in.Label, in.Key) }))
	case "DELETE":
		respond(w, v.Update(func(d *vault.Data) error { return d.DeleteRenderKey(in.Label) }))
	default:
		jsonErr(w, 405, "método não permitido")
	}
}

func (s *Server) renderServices(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var keys []render.Keyed
	_ = v.View(func(d *vault.Data) error {
		for _, k := range d.Settings.RenderKeys {
			keys = append(keys, render.Keyed{Label: k.Label, Key: k.Key})
		}
		return nil
	})
	if len(keys) == 0 {
		jsonErr(w, 400, "configure a API key do Render primeiro (⚙ Render)")
		return
	}
	markEgress(r, egRender)
	svcs, errs := render.AllServices(r.Context(), keys)
	type svcOut struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Type      string `json:"type"`
		Workspace string `json:"workspace"`
		KeyLabel  string `json:"key_label"`
		Project   string `json:"project"`
		EnvName   string `json:"environment"`
	}
	out := make([]svcOut, 0, len(svcs))
	for _, x := range svcs {
		out = append(out, svcOut{x.ID, x.Name, x.Type, x.OwnerName, x.KeyLabel, x.ProjectName, x.EnvName})
	}
	errOut := make([]string, 0, len(errs))
	for _, e := range errs {
		errOut = append(errOut, e.Error())
	}
	writeJSON(w, map[string]any{"services": out, "errors": errOut})
}

func (s *Server) renderLink(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Project, Env string
		ServiceID    string `json:"service_id"`
		Workspace    string `json:"workspace"`
		KeyLabel     string `json:"key_label"`
	}
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		e, err := d.EnsureEnv(in.Project, in.Env)
		if err != nil {
			return err
		}
		e.RenderServiceID, e.RenderWorkspace, e.RenderKeyLabel = in.ServiceID, in.Workspace, in.KeyLabel
		d.Log("render.link", in.Project+"/"+in.Env+" → "+in.Workspace+"/"+in.ServiceID)
		return nil
	}))
}

func (s *Server) linked(v *vault.Vault, project, env string) (id, label string, local map[string]string, err error) {
	err = v.View(func(d *vault.Data) error {
		e, err := d.Env(project, env)
		if err != nil {
			return err
		}
		if e.RenderServiceID == "" {
			return errors.New("este ambiente não está ligado a um serviço do Render")
		}
		id, label = e.RenderServiceID, e.RenderKeyLabel
		local, err = envMap(d, project, env)
		return err
	})
	return
}

func (s *Server) renderDiff(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	project, env := r.URL.Query().Get("project"), r.URL.Query().Get("env")
	id, label, local, err := s.linked(v, project, env)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	c, err := s.renderClient(v, label)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	markEgress(r, egRender)
	remote, err := c.EnvVars(r.Context(), id)
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	d := render.Compare(local, remote)
	writeJSON(w, map[string]any{"added": nz(d.Added), "changed": nz(d.Changed), "removed": nz(d.Removed)})
}

func nz(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func (s *Server) renderPull(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Project, Env string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	id, label, _, err := s.linked(v, in.Project, in.Env)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	c, err := s.renderClient(v, label)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	markEgress(r, egRender)
	remote, err := c.EnvVars(r.Context(), id)
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		for k, val := range remote {
			if e := d.SetVar(in.Project, in.Env, k, val); e != nil {
				return e
			}
		}
		d.Log("render.pull", fmt.Sprintf("%s/%s (%d variáveis)", in.Project, in.Env, len(remote)))
		return nil
	}))
}

func (s *Server) renderPush(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Project, Env string
		Confirm      bool
	}
	if r.Method != "POST" || readJSON(r, &in) != nil || !in.Confirm {
		jsonErr(w, 400, "confirmação necessária")
		return
	}
	id, label, local, err := s.linked(v, in.Project, in.Env)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	c, err := s.renderClient(v, label)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	markEgress(r, egRender)
	if err := c.SetEnvVars(r.Context(), id, local); err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	_ = v.Update(func(d *vault.Data) error {
		d.Log("render.push", fmt.Sprintf("%s/%s (%d variáveis)", in.Project, in.Env, len(local)))
		return nil
	})
	writeJSON(w, map[string]bool{"ok": true})
}

// renderImport creates project/env, links it to a Render service and pulls its variables.
func (s *Server) renderImport(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Project, Env, Workspace string
		ServiceID               string `json:"service_id"`
		KeyLabel                string `json:"key_label"`
	}
	if r.Method != "POST" || readJSON(r, &in) != nil || in.Project == "" || in.Env == "" || in.ServiceID == "" {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	c, err := s.renderClient(v, in.KeyLabel)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	markEgress(r, egRender)
	remote, err := c.EnvVars(r.Context(), in.ServiceID)
	if err != nil {
		jsonErr(w, 502, err.Error())
		return
	}
	err = v.Update(func(d *vault.Data) error {
		e, err := d.EnsureEnv(in.Project, in.Env)
		if err != nil {
			return err
		}
		e.RenderServiceID, e.RenderWorkspace, e.RenderKeyLabel = in.ServiceID, in.Workspace, in.KeyLabel
		d.Projects[in.Project].Group = in.Workspace
		for k, val := range remote {
			if err := d.SetVar(in.Project, in.Env, k, val); err != nil {
				return err
			}
		}
		d.Log("render.import", fmt.Sprintf("%s/%s ← %s/%s (%d variáveis)", in.Project, in.Env, in.Workspace, in.ServiceID, len(remote)))
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]int{"imported": len(remote)})
}

func validOnConflict(m string) bool { return m == "" || m == vault.VarKeep || m == vault.VarUpdate }

// renderImportAll imports every service of every stored key (see renderimport).
func (s *Server) renderImportAll(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		OnConflict string `json:"on_conflict"`
	}
	if r.Method != "POST" || readJSON(r, &in) != nil || !validOnConflict(in.OnConflict) {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	if connectorReady(v, egRender) {
		markEgress(r, egRender)
	}
	rep, err := renderimport.All(r.Context(), v, vault.VarImportOptions{OnConflict: in.OnConflict})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, rep)
}
