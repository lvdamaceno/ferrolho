package web

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/screenlock"
	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/winhello"
)

//go:embed static
var staticFS embed.FS

type Server struct {
	exe     *exeStamp // arquivo do executável na partida (aviso de atualização)
	ext     extState  // browser extension pairing (guarded by mu)
	Path    string    // vault path
	Version string    // app version, shown in the UI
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
	// KeepRunning turns off that exit (macOS app, which has a menu bar icon).
	KeepRunning bool

	// Reauth is how long a fresh password/Touch ID confirmation allows revealing
	// values (0 disables the extra confirmation).
	Reauth      time.Duration
	reauthUntil time.Time
}

func New(path string, idle time.Duration) *Server {
	s := &Server{Path: path, Idle: idle, KDF: vault.DefaultKDF, Reauth: 5 * time.Minute, LANPort: 47822}
	if exe, err := os.Executable(); err == nil {
		s.exe = stampExe(exe)
	}
	return s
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
				if s.AppMode && !s.KeepRunning && s.Quit != nil && now.Unix()-s.lastHit.Load() > 2*3600 && s.lastHit.Load() > 0 {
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
	mux.HandleFunc("/api/ext/rename", s.auth(s.extRenameUI))
	mux.HandleFunc("/api/codes", s.auth(s.backupCodesAPI))
	mux.HandleFunc("/ext/status", s.extStatus)
	mux.HandleFunc("/ext/pair", s.extPair)
	mux.HandleFunc("/ext/logins", s.extLogins)
	mux.HandleFunc("/ext/fill", s.extFill)
	mux.HandleFunc("/ext/totp", s.extTOTP)
	mux.HandleFunc("/ext/save", s.extSave)
	mux.HandleFunc("/ext/update", s.extUpdate)
	mux.HandleFunc("/api/setup", s.setup)
	mux.HandleFunc("/api/unlock", s.unlock)
	mux.HandleFunc("/api/unlock-touchid", s.quickUnlock("Touch ID", touchid.Enabled, touchid.Get, "ferrolho touchid on"))
	mux.HandleFunc("/api/fido/info", s.fidoInfo)
	mux.HandleFunc("/api/fido/enable", s.auth(s.fidoEnable))
	mux.HandleFunc("/api/fido/disable", s.auth(s.fidoDisable))
	mux.HandleFunc("/api/hello", s.auth(s.helloSet))
	mux.HandleFunc("/api/unlock-hello", s.quickUnlock("Windows Hello", winhello.Enabled, winhello.Get, "ative de novo em Configurações"))
	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || s.Quit == nil { // o app e o `ferrolho ui` definem Quit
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
	mux.HandleFunc("/api/update-check", s.auth(s.egress(egUpdate, "check", func(w http.ResponseWriter, r *http.Request, v *vault.Vault) { s.updateCheck(w, r) })))
	mux.HandleFunc("/api/update-download", s.auth(s.egress(egUpdate, "download", func(w http.ResponseWriter, r *http.Request, v *vault.Vault) { s.updateDownload(w, r) })))
	mux.HandleFunc("/api/egress", s.auth(s.egressAPI))
	mux.HandleFunc("/api/share/address", s.auth(s.shareAddress))
	mux.HandleFunc("/api/share/send", s.auth(s.shareSend))
	mux.HandleFunc("/api/share/preview", s.auth(s.sharePreview))
	mux.HandleFunc("/api/share/receive", s.auth(s.shareReceive))
	mux.HandleFunc("/api/connectors", s.auth(s.connectorsList))
	mux.HandleFunc("/api/connectors/enable", s.auth(s.connectorEnable))
	mux.HandleFunc("/api/connectors/account", s.auth(s.connectorAccount))
	mux.HandleFunc("/api/connectors/services", s.auth(s.egress(egConnector, "list", s.connectorServices)))
	mux.HandleFunc("/api/connectors/import-all", s.auth(s.egress(egConnector, "import", s.connectorImportAll)))
	mux.HandleFunc("/api/connectors/link", s.auth(s.connectorLink))
	mux.HandleFunc("/api/connectors/diff", s.auth(s.egress(egConnector, "diff", s.connectorDiff)))
	mux.HandleFunc("/api/connectors/pull", s.auth(s.egress(egConnector, "pull", s.connectorPull)))
	mux.HandleFunc("/api/connectors/push", s.auth(s.egress(egConnector, "push", s.connectorPush)))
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
	mux.HandleFunc("/api/render/services", s.auth(s.egress(egRender, "list", s.renderServices)))
	mux.HandleFunc("/api/render/link", s.auth(s.renderLink))
	mux.HandleFunc("/api/render/diff", s.auth(s.egress(egRender, "diff", s.renderDiff)))
	mux.HandleFunc("/api/render/import-all", s.auth(s.egress(egRender, "import", s.renderImportAll)))
	mux.HandleFunc("/api/render/import", s.auth(s.egress(egRender, "import", s.renderImport)))
	mux.HandleFunc("/api/render/pull", s.auth(s.egress(egRender, "pull", s.renderPull)))
	mux.HandleFunc("/api/render/push", s.auth(s.egress(egRender, "push", s.renderPush)))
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

func respond(w http.ResponseWriter, err error) {
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}
