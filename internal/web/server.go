// Package web serves Ferrolho's local browser UI. It only ever listens on loopback.
package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/renderimport"
	"github.com/lvdamaceno/ferrolho/internal/screenlock"
	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

//go:embed static
var staticFS embed.FS

type Server struct {
	Path string // vault path
	Idle time.Duration
	KDF  vault.KDFParams
	// StaticDir, when set, serves the UI from disk instead of the embedded copy
	// (development: edit the files and just refresh the page).
	StaticDir string

	mu       sync.Mutex
	v        *vault.Vault
	session  string
	lastSeen time.Time
	fails    int
	nextTry  time.Time
	host     string // expected Host header

	// Reauth is how long a fresh password/Touch ID confirmation allows revealing
	// values (0 disables the extra confirmation).
	Reauth      time.Duration
	reauthUntil time.Time
}

func New(path string, idle time.Duration) *Server {
	return &Server{Path: path, Idle: idle, KDF: vault.DefaultKDF, Reauth: 5 * time.Minute}
}

// Listen binds 127.0.0.1 (port 0 = random) and returns the listener.
func (s *Server) Listen(port int) (net.Listener, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	s.host = ln.Addr().String()
	return ln, nil
}

// Serve blocks until ctx is cancelled.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           s.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		last := time.Now().Round(0) // wall clock only: the monotonic clock pauses during sleep
		for {
			select {
			case <-ctx.Done():
				s.lock()
				_ = srv.Shutdown(context.Background())
				return
			case <-t.C:
				now := time.Now().Round(0)
				slept := now.Sub(last) > 20*time.Second // the Mac was asleep/suspended
				last = now
				s.mu.Lock()
				expired := s.v != nil && s.Idle > 0 && now.Sub(s.lastSeen.Round(0)) > s.Idle
				open := s.v != nil
				s.mu.Unlock()
				if open && (expired || slept || screenlock.Locked()) {
					s.lock()
				}
			}
		}
	}()
	err := srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) lock() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.v != nil {
		s.v.Lock()
		s.v = nil
	}
	s.session = ""
	s.reauthUntil = time.Time{}
}

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	if s.StaticDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(s.StaticDir)))
	} else {
		sub, _ := fs.Sub(staticFS, "static")
		mux.Handle("/", http.FileServer(http.FS(sub)))
	}

	mux.HandleFunc("/api/state", s.state)
	mux.HandleFunc("/api/setup", s.setup)
	mux.HandleFunc("/api/unlock", s.unlock)
	mux.HandleFunc("/api/unlock-touchid", s.unlockTouchID)
	mux.HandleFunc("/api/lock", s.auth(func(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
		s.lock()
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/reauth", s.auth(s.reauth))
	mux.HandleFunc("/api/tree", s.auth(s.tree))
	mux.HandleFunc("/api/reveal", s.auth(s.reveal))
	mux.HandleFunc("/api/var", s.auth(s.varHandler))
	mux.HandleFunc("/api/secret", s.auth(s.secretHandler))
	mux.HandleFunc("/api/env", s.auth(s.envHandler))
	mux.HandleFunc("/api/import", s.auth(s.importEnv))
	mux.HandleFunc("/api/export", s.auth(s.exportEnv))
	mux.HandleFunc("/api/generate", s.auth(s.generate))
	mux.HandleFunc("/api/audit", s.auth(s.audit))
	mux.HandleFunc("/api/render/key", s.auth(s.renderKey))
	mux.HandleFunc("/api/render/services", s.auth(s.renderServices))
	mux.HandleFunc("/api/render/link", s.auth(s.renderLink))
	mux.HandleFunc("/api/render/diff", s.auth(s.renderDiff))
	mux.HandleFunc("/api/render/import-all", s.auth(s.renderImportAll))
	mux.HandleFunc("/api/render/import", s.auth(s.renderImport))
	mux.HandleFunc("/api/render/pull", s.auth(s.renderPull))
	mux.HandleFunc("/api/render/push", s.auth(s.renderPush))
	return s.secure(mux)
}

// secure applies Host/Origin/CSRF checks and strict security headers.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		// DNS-rebinding defence: only our exact loopback host is accepted.
		if r.Host != s.host && r.Host != "localhost:"+strings.Split(s.host, ":")[1] {
			http.Error(w, "host inválido", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
				http.Error(w, "origem inválida", http.StatusForbidden)
				return
			}
			if r.Header.Get("X-Ferrolho") != "1" {
				http.Error(w, "cabeçalho CSRF ausente", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) auth(fn func(http.ResponseWriter, *http.Request, *vault.Vault)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		v, sess := s.v, s.session
		c, err := r.Cookie("ferrolho_session")
		ok := v != nil && err == nil && sess != "" && subtle.ConstantTimeCompare([]byte(c.Value), []byte(sess)) == 1
		if ok {
			s.lastSeen = time.Now()
		}
		s.mu.Unlock()
		if !ok {
			jsonErr(w, http.StatusUnauthorized, "cofre travado")
			return
		}
		fn(w, r, v)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func readJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, map[string]bool{"exists": vault.Exists(s.Path), "unlocked": s.v != nil, "touchid": touchid.Enabled(s.Path)})
}

func (s *Server) startSession(w http.ResponseWriter, v *vault.Vault) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	s.session = hex.EncodeToString(b)
	s.v = v
	s.lastSeen = time.Now()
	s.reauthUntil = time.Now().Add(s.Reauth) // just authenticated
	s.fails = 0
	http.SetCookie(w, &http.Cookie{Name: "ferrolho_session", Value: s.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := vault.Create(s.Path, in.Password, s.KDF)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	s.startSession(w, v)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) unlock(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if wait := time.Until(s.nextTry); wait > 0 {
		jsonErr(w, 429, fmt.Sprintf("muitas tentativas; aguarde %ds", int(wait.Seconds())+1))
		return
	}
	if s.v != nil {
		s.v.Lock()
		s.v = nil
	}
	v, err := vault.Open(s.Path, in.Password)
	if err != nil {
		s.fails++
		backoff := time.Duration(1<<min(s.fails, 6)) * time.Second // 2s .. 64s
		s.nextTry = time.Now().Add(backoff)
		jsonErr(w, 401, err.Error())
		return
	}
	s.startSession(w, v)
	writeJSON(w, map[string]bool{"ok": true})
}

// unlockTouchID shows the macOS Touch ID prompt on this Mac, then unlocks.
func (s *Server) unlockTouchID(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !touchid.Enabled(s.Path) {
		jsonErr(w, 400, "Touch ID não está ativado (rode: ferrolho touchid on)")
		return
	}
	if wait := time.Until(s.nextTry); wait > 0 {
		jsonErr(w, 429, fmt.Sprintf("aguarde %ds", int(wait.Seconds())+1))
		return
	}
	pw, err := touchid.Get(s.Path)
	if err != nil {
		jsonErr(w, 401, "Touch ID não concluído: "+err.Error())
		return
	}
	if s.v != nil {
		s.v.Lock()
		s.v = nil
	}
	v, err := vault.Open(s.Path, pw)
	if err != nil {
		jsonErr(w, 401, err.Error()+" — rode: ferrolho touchid on")
		return
	}
	s.startSession(w, v)
	writeJSON(w, map[string]bool{"ok": true})
}

type varInfo struct {
	Key       string    `json:"key"`
	UpdatedAt time.Time `json:"updated_at"`
	Versions  int       `json:"versions"`
}

func (s *Server) tree(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	type envOut struct {
		Name            string    `json:"name"`
		RenderServiceID string    `json:"render_service_id"`
		RenderWorkspace string    `json:"render_workspace"`
		RenderKeyLabel  string    `json:"render_key_label"`
		Vars            []varInfo `json:"vars"`
	}
	type projOut struct {
		Name    string    `json:"name"`
		Group   string    `json:"group"`
		Envs    []envOut  `json:"envs"`
		Secrets []varInfo `json:"secrets"`
	}
	out := []projOut{}
	_ = v.View(func(d *vault.Data) error {
		for _, pn := range vault.SortedKeys(d.Projects) {
			p := d.Projects[pn]
			po := projOut{Name: pn, Group: p.Group, Envs: []envOut{}, Secrets: []varInfo{}}
			if po.Group == "" { // data imported before groups existed: infer the workspace
				ws := ""
				for _, e := range p.Envs {
					if e.RenderWorkspace == "" || (ws != "" && ws != e.RenderWorkspace) {
						ws = ""
						break
					}
					ws = e.RenderWorkspace
				}
				po.Group = ws
			}
			for _, en := range vault.SortedKeys(p.Envs) {
				e := p.Envs[en]
				eo := envOut{Name: en, RenderServiceID: e.RenderServiceID, RenderWorkspace: e.RenderWorkspace, RenderKeyLabel: e.RenderKeyLabel, Vars: []varInfo{}}
				for _, k := range vault.SortedKeys(e.Vars) {
					eo.Vars = append(eo.Vars, varInfo{k, e.Vars[k].UpdatedAt, len(e.Vars[k].History) + 1})
				}
				po.Envs = append(po.Envs, eo)
			}
			for _, k := range vault.SortedKeys(p.Secrets) {
				po.Secrets = append(po.Secrets, varInfo{k, p.Secrets[k].UpdatedAt, len(p.Secrets[k].History) + 1})
			}
			out = append(out, po)
		}
		return nil
	})
	writeJSON(w, out)
}

// reveal returns one value (and its history) on demand, logging the access.
// needReauth answers 403 {code:"reauth"} unless the user confirmed recently.
func (s *Server) needReauth(w http.ResponseWriter) bool {
	s.mu.Lock()
	ok := s.Reauth <= 0 || time.Now().Before(s.reauthUntil)
	s.mu.Unlock()
	if ok {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "confirme sua identidade para ver valores", "code": "reauth"})
	return true
}

// reauth confirms the user again (master password or Touch ID) without
// replacing the open vault.
func (s *Server) reauth(w http.ResponseWriter, r *http.Request, _ *vault.Vault) {
	var in struct {
		Password string
		Touchid  bool
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	s.mu.Lock()
	if wait := time.Until(s.nextTry); wait > 0 {
		s.mu.Unlock()
		jsonErr(w, 429, fmt.Sprintf("muitas tentativas; aguarde %ds", int(wait.Seconds())+1))
		return
	}
	s.mu.Unlock()
	pw := in.Password
	if in.Touchid {
		if !touchid.Enabled(s.Path) {
			jsonErr(w, 400, "Touch ID não está ativado")
			return
		}
		var err error
		if pw, err = touchid.Get(s.Path); err != nil {
			jsonErr(w, 401, "Touch ID não concluído: "+err.Error())
			return
		}
	}
	chk, err := vault.Open(s.Path, pw)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.fails++
		s.nextTry = time.Now().Add(time.Duration(1<<min(s.fails, 6)) * time.Second)
		jsonErr(w, 401, err.Error())
		return
	}
	chk.Lock()
	s.fails = 0
	s.reauthUntil = time.Now().Add(s.Reauth)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) reveal(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if s.needReauth(w) {
		return
	}
	q := r.URL.Query()
	project, env, key := q.Get("project"), q.Get("env"), q.Get("key")
	var sec vault.Secret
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
		return nil
	})
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	writeJSON(w, sec)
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
	var in struct{ Project, Env string }
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	var err error
	switch r.Method {
	case "POST":
		err = v.Update(func(d *vault.Data) error {
			if in.Env == "" {
				_, e := d.EnsureProject(in.Project)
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

func respond(w http.ResponseWriter, err error) {
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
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

// renderImportAll imports every service of every stored key (see renderimport).
func (s *Server) renderImportAll(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	rep, err := renderimport.All(r.Context(), v)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, rep)
}
