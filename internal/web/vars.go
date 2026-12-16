package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

type varInfo struct {
	Key       string    `json:"key"`
	UpdatedAt time.Time `json:"updated_at"`
	Versions  int       `json:"versions"`
	Kind      string    `json:"kind,omitempty"`
	Favorite  bool      `json:"favorite,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	TOTP      bool      `json:"totp,omitempty"`
	Files     int       `json:"files,omitempty"`
	Category  string    `json:"category,omitempty"`
	User      string    `json:"user,omitempty"`       // visible "user/e-mail" field of a login
	URL       string    `json:"url,omitempty"`        // visible "URL/site" field of a login
	SSID      string    `json:"ssid,omitempty"`       // Wi-Fi network name (kind wifi)
	Security  string    `json:"security,omitempty"`   // Wi-Fi security type
	Due       bool      `json:"due,omitempty"`        // rotation overdue or expiring
	Sub       string    `json:"sub,omitempty"`        // non-secret summary of cards, identities, licenses and keys
	CodesLeft int       `json:"codes_left,omitempty"` // códigos de recuperação de 2FA disponíveis (só a contagem)
	CodesUsed int       `json:"codes_used,omitempty"`
}

func infoOf(k string, s *vault.Secret, now time.Time) varInfo {
	due := s.ExpiresAt != nil && s.ExpiresAt.Before(now.Add(14*24*time.Hour))
	if s.RotateDays > 0 && now.Sub(s.UpdatedAt) >= time.Duration(s.RotateDays)*24*time.Hour {
		due = true
	}
	user, link := loginHints(s)
	left, used := vault.BackupCodeCounts(s)
	return varInfo{CodesLeft: left, CodesUsed: used, Key: k, UpdatedAt: s.UpdatedAt, Versions: len(s.History) + 1, Kind: s.Kind, Favorite: s.Favorite, Tags: s.Tags, TOTP: s.TOTP != "", Files: len(s.Attachments), Due: due, Category: s.Category, User: user, URL: link, SSID: fieldValue(s, "ssid"), Sub: subOf(s), Security: fieldValue(s, "segurança", "seguranca", "security")}
}

func (s *Server) tree(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	type envOut struct {
		Name            string      `json:"name"`
		RenderServiceID string      `json:"render_service_id"`
		RenderWorkspace string      `json:"render_workspace"`
		RenderKeyLabel  string      `json:"render_key_label"`
		Link            *vault.Link `json:"link"`
		Vars            []varInfo   `json:"vars"`
	}
	type projOut struct {
		Name    string    `json:"name"`
		Group   string    `json:"group"`
		Envs    []envOut  `json:"envs"`
		Secrets []varInfo `json:"secrets"`
	}
	out := []projOut{}
	now := time.Now()
	_ = v.View(func(d *vault.Data) error {
		for _, pn := range vault.SortedKeys(d.Projects) {
			p := d.Projects[pn]
			po := projOut{Name: pn, Group: p.Workspace(), Envs: []envOut{}, Secrets: []varInfo{}}
			for _, en := range vault.SortedKeys(p.Envs) {
				e := p.Envs[en]
				eo := envOut{Name: en, RenderServiceID: e.RenderServiceID, RenderWorkspace: e.RenderWorkspace, RenderKeyLabel: e.RenderKeyLabel, Link: e.Link, Vars: []varInfo{}}
				for _, k := range vault.SortedKeys(e.Vars) {
					eo.Vars = append(eo.Vars, infoOf(k, e.Vars[k], now))
				}
				po.Envs = append(po.Envs, eo)
			}
			for _, k := range vault.SortedKeys(p.Secrets) {
				po.Secrets = append(po.Secrets, infoOf(k, p.Secrets[k], now))
			}
			out = append(out, po)
		}
		return nil
	})
	writeJSON(w, out)
}

func (s *Server) reveal(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if s.needReauth(w) {
		return
	}
	q := r.URL.Query()
	project, env, key := q.Get("project"), q.Get("env"), q.Get("key")
	var sec vault.Secret
	var codesLeft, codesUsed int
	err := v.Update(func(d *vault.Data) error {
		var p *vault.Secret
		var err error
		if env == "" {
			p, err = d.GetSecret(project, key)
			if err == nil {
				d.Log("secret.reveal", project+" "+key)
			}
		} else {
			p, err = d.GetVar(project, env, key)
			if err == nil {
				d.Log("var.reveal", project+"/"+env+" "+key)
			}
		}
		if err != nil {
			return err
		}
		sec = *p
		codesLeft, codesUsed = vault.BackupCodeCounts(p)
		sec.BackupCodes = nil // os códigos só saem por /api/codes (uma ação explícita, um por vez)
		sec.Attachments = nil
		for _, a := range p.Attachments {
			sec.Attachments = append(sec.Attachments, vault.Attachment{Name: a.Name}) // names only; download is separate
		}
		return nil
	})
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	writeJSON(w, struct {
		vault.Secret
		CodesLeft int `json:"codes_left,omitempty"`
		CodesUsed int `json:"codes_used,omitempty"`
	}{sec, codesLeft, codesUsed})
}

func (s *Server) varHandler(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Project, Env, Key, Value string }
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	var err error
	switch r.Method {
	case "POST":
		err = v.Update(func(d *vault.Data) error { return d.SetVar(in.Project, in.Env, in.Key, in.Value) })
	case "DELETE":
		err = v.Update(func(d *vault.Data) error { return d.DeleteVar(in.Project, in.Env, in.Key) })
	default:
		err = errors.New("método não permitido")
	}
	respond(w, err)
}

func (s *Server) secretHandler(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Project, Name, Value string }
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	var err error
	switch r.Method {
	case "POST":
		err = v.Update(func(d *vault.Data) error { return d.SetSecret(in.Project, in.Name, in.Value) })
	case "DELETE":
		err = v.Update(func(d *vault.Data) error { return d.DeleteSecret(in.Project, in.Name) })
	default:
		err = errors.New("método não permitido")
	}
	respond(w, err)
}

func (s *Server) envHandler(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Project, Env, Workspace string }
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	in.Workspace = strings.TrimSpace(in.Workspace)
	if len([]rune(in.Workspace)) > 100 {
		jsonErr(w, 400, "nome do workspace muito longo (máximo 100 caracteres)")
		return
	}
	var err error
	switch r.Method {
	case "POST":
		err = v.Update(func(d *vault.Data) error {
			if in.Env == "" {
				_, existed := d.Projects[in.Project]
				p, e := d.EnsureProject(in.Project)
				if e == nil && !existed && in.Workspace != "" {
					p.Group = in.Workspace // only for a brand new project
				}
				return e
			}
			_, e := d.EnsureEnv(in.Project, in.Env)
			return e
		})
	case "DELETE":
		err = v.Update(func(d *vault.Data) error { return d.DeleteEnv(in.Project, in.Env) })
	default:
		err = errors.New("método não permitido")
	}
	respond(w, err)
}

func (s *Server) importEnv(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Project, Env, Text string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	vars, err := vault.ParseDotenv(in.Text)
	if err == nil {
		err = v.Update(func(d *vault.Data) error {
			for k, val := range vars {
				if e := d.SetVar(in.Project, in.Env, k, val); e != nil {
					return e
				}
			}
			d.Log("env.import", fmt.Sprintf("%s/%s (%d variáveis)", in.Project, in.Env, len(vars)))
			return nil
		})
	}
	respond(w, err)
}

func (s *Server) exportEnv(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if s.needReauth(w) {
		return
	}
	project, env := r.URL.Query().Get("project"), r.URL.Query().Get("env")
	var text string
	err := v.Update(func(d *vault.Data) error {
		vars, err := envMap(d, project, env)
		if err != nil {
			return err
		}
		d.Log("env.export", project+"/"+env)
		text = vault.FormatDotenv(vars)
		return nil
	})
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	writeJSON(w, map[string]string{"text": text})
}

func envMap(d *vault.Data, project, env string) (map[string]string, error) {
	e, err := d.Env(project, env)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(e.Vars))
	for k, s := range e.Vars {
		out[k] = s.Value
	}
	return out, nil
}

func (s *Server) generate(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	n := 24
	fmt.Sscanf(r.URL.Query().Get("length"), "%d", &n)
	p, err := vault.GeneratePassword(n, r.URL.Query().Get("symbols") != "0")
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]string{"password": p})
}

func (s *Server) audit(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var out []vault.AuditEntry
	_ = v.View(func(d *vault.Data) error {
		out = append(out, d.Audit...)
		return nil
	})
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	if out == nil {
		out = []vault.AuditEntry{}
	}
	writeJSON(w, out)
}

// loginHints picks the non-secret user and URL fields of an item so the password
// cards can show them without revealing anything.
func loginHints(s *vault.Secret) (user, link string) {
	for _, f := range s.Fields {
		if f.Secret || f.Value == "" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(f.Name)) {
		case "usuário", "usuario", "user", "username", "e-mail", "email", "login":
			if user == "" {
				user = f.Value
			}
		case "url", "site", "link", "website":
			if link == "" {
				link = f.Value
			}
		}
	}
	if len(user) > 200 {
		user = user[:200]
	}
	if len(link) > 500 {
		link = ""
	}
	return
}

// fieldValue returns the first non-empty, non-hidden field with one of the names.
func fieldValue(s *vault.Secret, names ...string) string {
	for _, f := range s.Fields {
		if f.Secret || f.Value == "" {
			continue
		}
		n := strings.ToLower(strings.TrimSpace(f.Name))
		for _, w := range names {
			if n == w {
				return f.Value
			}
		}
	}
	return ""
}

// subOf summarises an item that is not a login with its first visible fields
// (cardholder, expiry...). Hidden fields and the main value never appear.
func subOf(s *vault.Secret) string {
	if s.Kind == "" || s.Kind == "login" || s.Kind == "wifi" || s.Kind == "note" {
		return ""
	}
	var parts []string
	for _, f := range s.Fields {
		if !f.Secret && f.Value != "" && len(parts) < 2 {
			parts = append(parts, f.Value)
		}
	}
	return strings.Join(parts, " · ")
}
