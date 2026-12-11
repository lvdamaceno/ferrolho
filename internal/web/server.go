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
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/connimport"
	"github.com/lvdamaceno/ferrolho/internal/render"
	"github.com/lvdamaceno/ferrolho/internal/renderimport"
	"github.com/lvdamaceno/ferrolho/internal/screenlock"
	"github.com/lvdamaceno/ferrolho/internal/share"
	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/winhello"
)

//go:embed static
var staticFS embed.FS

type Server struct {
	ext     extState // browser extension pairing (guarded by mu)
	Path    string   // vault path
	Version string   // app version, shown in the UI
	Idle    time.Duration
	KDF     vault.KDFParams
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

	// RemoteHost, quando definido (xxx.ts.net), também aceita esse nome no Host, com um
	// perfil restrito (remote.go). RemoteLogin, se definido, exige essa conta do Tailscale.
	RemoteHost  string
	RemoteLogin string

	lan       atomic.Pointer[lanState] // modo de rede local (lan.go); nil = desligado
	lanMu     sync.Mutex
	lanCancel context.CancelFunc
	rootCtx   context.Context
	LANPort   int // porta do modo de rede local (padrão 47822)

	// AppMode is set when run as a desktop app: the UI offers "Quit" and the
	// server exits after a long time without any request.
	AppMode bool
	Quit    func()
	lastHit atomic.Int64 // unix seconds of the last request

	// Reauth is how long a fresh password/Touch ID confirmation allows revealing
	// values (0 disables the extra confirmation).
	Reauth      time.Duration
	reauthUntil time.Time
}

func New(path string, idle time.Duration) *Server {
	return &Server{Path: path, Idle: idle, KDF: vault.DefaultKDF, Reauth: 5 * time.Minute, LANPort: 47822}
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
	s.rootCtx = ctx
	if s.lan.Load() != nil {
		if err := s.startLAN(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "aviso:", err)
		}
	}
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		last := time.Now().Round(0) // wall clock only: the monotonic clock pauses during sleep
		lastBackup := time.Time{}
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
				if now.Sub(lastBackup) > 30*time.Minute {
					lastBackup = now
					s.mu.Lock()
					cur := s.v
					s.mu.Unlock()
					if cur != nil {
						_, _ = cur.BackupIfDue(now)
					}
				}
				s.mu.Lock()
				expired := s.v != nil && s.Idle > 0 && now.Sub(s.lastSeen.Round(0)) > s.Idle
				open := s.v != nil
				s.mu.Unlock()
				if s.AppMode && s.Quit != nil && now.Unix()-s.lastHit.Load() > 2*3600 && s.lastHit.Load() > 0 {
					s.lock()
					s.Quit()
				}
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
	var files http.Handler
	if s.StaticDir != "" {
		files = http.FileServer(http.Dir(s.StaticDir))
	} else {
		sub, _ := fs.Sub(staticFS, "static")
		files = http.FileServer(http.FS(sub))
	}
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.webmanifest" { // o Go não conhece esta extensão
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		// No celular o ícone da tela de início vai dentro da própria página: o iOS busca o ícone por fora do
		// Safari e, se o certificado ainda não for confiável, mostraria só uma letra.
		if isLANReq(r) && (r.URL.Path == "/" || r.URL.Path == "/index.html" || r.URL.Path == "/lan.html") && s.StaticDir == "" {
			if page := lanPageWithIcon(r.URL.Path); page != nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(page)
				return
			}
		}
		// No celular (rede local) os ícones levam um selo de telefone, para distinguir do app do computador.
		if isLANReq(r) && phoneIcons[r.URL.Path] {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/phone" + r.URL.Path
			files.ServeHTTP(w, r2)
			return
		}
		files.ServeHTTP(w, r)
	}))

	mux.HandleFunc("/lan/cert.crt", s.lanCert)
	mux.HandleFunc("/lan/ferrolho.mobileconfig", s.lanProfile)
	mux.HandleFunc("/lan/info", s.lanInfo)
	mux.HandleFunc("/api/releases", s.auth(s.releasesAPI))
	mux.HandleFunc("/api/releases/seen", s.auth(s.releasesSeenAPI))
	mux.HandleFunc("/api/lan/pair", s.lanPair)
	mux.HandleFunc("/api/lan/status", s.auth(s.lanStatusAPI))
	mux.HandleFunc("/api/lan/enable", s.auth(s.lanEnableAPI))
	mux.HandleFunc("/api/lan/disable", s.auth(s.lanDisableAPI))
	mux.HandleFunc("/api/lan/code", s.auth(s.lanCodeAPI))
	mux.HandleFunc("/api/lan/revoke", s.auth(s.lanRevokeAPI))
	mux.HandleFunc("/api/state", s.state)
	mux.HandleFunc("/api/ext/code", s.auth(s.extCodeUI))
	mux.HandleFunc("/api/ext/list", s.auth(s.extListUI))
	mux.HandleFunc("/api/ext/revoke", s.auth(s.extRevokeUI))
	mux.HandleFunc("/ext/status", s.extStatus)
	mux.HandleFunc("/ext/pair", s.extPair)
	mux.HandleFunc("/ext/logins", s.extLogins)
	mux.HandleFunc("/ext/fill", s.extFill)
	mux.HandleFunc("/ext/totp", s.extTOTP)
	mux.HandleFunc("/ext/save", s.extSave)
	mux.HandleFunc("/api/setup", s.setup)
	mux.HandleFunc("/api/unlock", s.unlock)
	mux.HandleFunc("/api/unlock-touchid", s.quickUnlock("Touch ID", touchid.Enabled, touchid.Get, "ferrolho touchid on"))
	mux.HandleFunc("/api/fido/info", s.fidoInfo)
	mux.HandleFunc("/api/fido/enable", s.auth(s.fidoEnable))
	mux.HandleFunc("/api/fido/disable", s.auth(s.fidoDisable))
	mux.HandleFunc("/api/hello", s.auth(s.helloSet))
	mux.HandleFunc("/api/unlock-hello", s.quickUnlock("Windows Hello", winhello.Enabled, winhello.Get, "ative de novo em Configurações"))
	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || !s.AppMode || s.Quit == nil {
			jsonErr(w, 405, "indisponível")
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(200 * time.Millisecond); s.Quit() }()
	})
	mux.HandleFunc("/api/lock", s.auth(func(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
		s.lock()
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/reauth", s.auth(s.reauth))
	mux.HandleFunc("/api/update-check", s.auth(func(w http.ResponseWriter, r *http.Request, v *vault.Vault) { s.updateCheck(w, r) }))
	mux.HandleFunc("/api/update-download", s.auth(func(w http.ResponseWriter, r *http.Request, v *vault.Vault) { s.updateDownload(w, r) }))
	mux.HandleFunc("/api/share/address", s.auth(s.shareAddress))
	mux.HandleFunc("/api/share/send", s.auth(s.shareSend))
	mux.HandleFunc("/api/share/receive", s.auth(s.shareReceive))
	mux.HandleFunc("/api/connectors", s.auth(s.connectorsList))
	mux.HandleFunc("/api/connectors/enable", s.auth(s.connectorEnable))
	mux.HandleFunc("/api/connectors/account", s.auth(s.connectorAccount))
	mux.HandleFunc("/api/connectors/services", s.auth(s.connectorServices))
	mux.HandleFunc("/api/connectors/import-all", s.auth(s.connectorImportAll))
	mux.HandleFunc("/api/connectors/link", s.auth(s.connectorLink))
	mux.HandleFunc("/api/connectors/diff", s.auth(s.connectorDiff))
	mux.HandleFunc("/api/connectors/pull", s.auth(s.connectorPull))
	mux.HandleFunc("/api/connectors/push", s.auth(s.connectorPush))
	s.registerExtras(mux)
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
		s.lastHit.Store(time.Now().Unix())
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; manifest-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		// DNS-rebinding defence: only our exact loopback host (or the opt-in remote name) is accepted.
		lan := isLANReq(r)
		remote := lan || s.isRemote(r)
		switch {
		case lan:
			if !s.lanGuard(w, r) {
				return
			}
			w = &secureCookieWriter{ResponseWriter: w}
		case remote:
			if !s.remoteGuard(w, r) {
				return
			}
			h.Set("Strict-Transport-Security", "max-age=31536000")
			w = &secureCookieWriter{ResponseWriter: w}
		case r.Host != s.host && r.Host != "localhost:"+strings.Split(s.host, ":")[1]:
			http.Error(w, "host inválido", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			o := r.Header.Get("Origin")
			// Extensions call /ext/ from their own origin; the handlers check it and the token.
			extOK := strings.HasPrefix(r.URL.Path, "/ext/") && isExtOrigin(o)
			want := "http://" + r.Host
			if remote {
				want = "https://" + r.Host
			}
			if o != "" && o != want && !extOK {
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
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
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
	kf := false
	if vault.Exists(s.Path) {
		kf, _ = vault.NeedsKeyFile(s.Path)
	}
	// Pelo celular (acesso restrito) não há Touch ID, Windows Hello nem chave de segurança: são do computador.
	restricted := isLANReq(r) || s.isRemote(r)
	writeJSON(w, map[string]any{"exists": vault.Exists(s.Path), "unlocked": s.v != nil, "touchid": touchid.Enabled(s.Path) && !restricted, "hello": winhello.Enabled(s.Path) && !restricted, "hello_ok": winhello.Supported() && !restricted, "fido": fidoEnabled(s.Path) && !restricted, "keyfile": kf,
		"restricted": restricted, "app": s.AppMode, "version": s.Version, "vault": strings.TrimSuffix(filepath.Base(s.Path), ".db"), "vaults": s.vaultNames()})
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
	var in struct {
		Password string
		Keyfile  []byte
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := vault.CreateWithKeyFile(s.Path, in.Password, in.Keyfile, s.KDF)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	s.startSession(w, v)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) unlock(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string
		Keyfile  []byte
	}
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
	v, err := vault.OpenWithKeyFile(s.Path, in.Password, in.Keyfile)
	if errors.Is(err, vault.ErrKeyFile) { // not a guess: don't penalize
		jsonErr(w, 401, err.Error())
		return
	}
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

// quickUnlock builds the handler of a biometric unlock (Touch ID, Windows Hello): the
// system shows its own prompt, hands back the stored master password, and the
// vault opens with the usual rate limit.
func (s *Server) quickUnlock(name string, enabled func(string) bool, get func(string) (string, error), redo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			jsonErr(w, 405, "método não permitido")
			return
		}
		var tin struct{ Keyfile []byte }
		_ = readJSON(r, &tin)
		s.mu.Lock()
		defer s.mu.Unlock()
		if !enabled(s.Path) {
			jsonErr(w, 400, name+" não está ativado")
			return
		}
		if wait := time.Until(s.nextTry); wait > 0 {
			jsonErr(w, 429, fmt.Sprintf("aguarde %ds", int(wait.Seconds())+1))
			return
		}
		pw, err := get(s.Path)
		if err != nil {
			jsonErr(w, 401, name+" não concluído: "+err.Error())
			return
		}
		if s.v != nil {
			s.v.Lock()
			s.v = nil
		}
		v, err := vault.OpenWithKeyFile(s.Path, pw, tin.Keyfile)
		if err != nil {
			jsonErr(w, 401, err.Error()+" — "+redo)
			return
		}
		s.startSession(w, v)
		writeJSON(w, map[string]bool{"ok": true})
	}
}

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
	User      string    `json:"user,omitempty"`     // visible "user/e-mail" field of a login
	URL       string    `json:"url,omitempty"`      // visible "URL/site" field of a login
	SSID      string    `json:"ssid,omitempty"`     // Wi-Fi network name (kind wifi)
	Security  string    `json:"security,omitempty"` // Wi-Fi security type
	Due       bool      `json:"due,omitempty"`      // rotation overdue or expiring
	Sub       string    `json:"sub,omitempty"`      // non-secret summary of cards, identities, licenses and keys
}

func infoOf(k string, s *vault.Secret, now time.Time) varInfo {
	due := s.ExpiresAt != nil && s.ExpiresAt.Before(now.Add(14*24*time.Hour))
	if s.RotateDays > 0 && now.Sub(s.UpdatedAt) >= time.Duration(s.RotateDays)*24*time.Hour {
		due = true
	}
	user, link := loginHints(s)
	return varInfo{Key: k, UpdatedAt: s.UpdatedAt, Versions: len(s.History) + 1, Kind: s.Kind, Favorite: s.Favorite, Tags: s.Tags, TOTP: s.TOTP != "", Files: len(s.Attachments), Due: due, Category: s.Category, User: user, URL: link, SSID: fieldValue(s, "ssid"), Sub: subOf(s), Security: fieldValue(s, "segurança", "seguranca", "security")}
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
		Keyfile  []byte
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
	chk, err := vault.OpenWithKeyFile(s.Path, pw, in.Keyfile)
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
	rep, err := renderimport.All(r.Context(), v, vault.VarImportOptions{OnConflict: in.OnConflict})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, rep)
}

// ---- end-to-end encrypted hand-off of single secrets ----

func (s *Server) shareAddress(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var addr string
	if err := v.Update(func(d *vault.Data) (err error) { addr, err = d.ShareAddress(); return }); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	fp, _ := share.Fingerprint(addr)
	writeJSON(w, map[string]string{"address": addr, "fingerprint": fp})
}

func (s *Server) shareSend(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ To, Name, Value, Note string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	text, err := share.Seal(in.To, share.Payload{Name: in.Name, Value: in.Value, Note: in.Note})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	fp, _ := share.Fingerprint(in.To)
	_ = v.Update(func(d *vault.Data) error { d.Log("share.send", "para "+fp); return nil })
	writeJSON(w, map[string]string{"text": text, "fingerprint": fp})
}

func (s *Server) shareReceive(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Text, Project, Env, Name string }
	// O JSON escapa aspas e quebras de linha; 2x cobre o texto cifrado com folga.
	r.Body = http.MaxBytesReader(w, r.Body, int64(2*share.MaxArmoredSize))
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida ou arquivo cifrado grande demais")
		return
	}
	var p *share.Payload
	var saved string
	err := v.Update(func(d *vault.Data) (err error) {
		p, saved, err = d.ReceiveSealed(in.Text, in.Project, in.Env, in.Name)
		return
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]string{"name": saved, "note": p.Note})
}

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
			TokenURL: "https://dashboard.render.com/u/settings?add-api-key", Caps: connector.Caps{Read: true, Write: true}},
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
