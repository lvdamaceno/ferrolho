package web

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// Browser extension support.
//
// The extension talks to the running app over the loopback address, under /ext/.
// Defences, in order: the usual Host check; the request must come from an
// extension origin (a web page always carries its own https origin, which is
// refused); the extension must have been paired by the user inside the app with a
// short-lived one-time code; every call carries a bearer token whose hash is kept
// inside the (encrypted) vault and that is bound to the extension's origin; and a
// password is only ever handed over for an address that matches the saved login.
const (
	extCodeTTL  = 2 * time.Minute
	extMaxTries = 5
	// o horário do último uso de cada navegador só vai para o cofre depois deste intervalo
	extPersistUseEvery = time.Hour
)

func isExtOrigin(o string) bool {
	return strings.HasPrefix(o, "chrome-extension://") || strings.HasPrefix(o, "moz-extension://")
}

func sha256hex(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ---------- matching a page address to a saved login ----------

var twoPartSuffixes = map[string]bool{"com.br": true, "net.br": true, "org.br": true, "gov.br": true, "edu.br": true, "co.uk": true, "org.uk": true, "ac.uk": true, "gov.uk": true,
	"com.au": true, "net.au": true, "org.au": true, "co.jp": true, "com.mx": true, "com.ar": true, "com.pt": true, "co.za": true, "co.nz": true, "com.co": true, "com.cn": true, "co.in": true}

// Hosting domains where every subdomain belongs to a different person: a login saved
// for one of them must never be offered on its sibling subdomains.
var sharedHosts = map[string]bool{"github.io": true, "gitlab.io": true, "vercel.app": true, "netlify.app": true, "herokuapp.com": true, "pages.dev": true, "workers.dev": true,
	"onrender.com": true, "web.app": true, "firebaseapp.com": true, "blogspot.com": true, "azurewebsites.net": true, "cloudfront.net": true, "amazonaws.com": true, "fly.dev": true, "railway.app": true,
	"surge.sh": true, "glitch.me": true, "repl.co": true, "ngrok.io": true, "ngrok-free.app": true}

type site struct{ host, port string }

// parseSite normalizes an address into host and port. page=true applies the
// stricter rules for the address of the open tab: https only (http is accepted
// just for the local machine, so a password is never sent in clear text).
func parseSite(raw string, page bool) (site, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2048 {
		return site{}, false
	}
	if !strings.Contains(raw, "://") {
		if page {
			return site{}, false
		}
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return site{}, false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if page {
		local := host == "localhost" || host == "127.0.0.1" || host == "::1"
		if u.Scheme != "https" && !(u.Scheme == "http" && local) {
			return site{}, false
		}
	} else if u.Scheme != "https" && u.Scheme != "http" {
		return site{}, false
	}
	host = strings.TrimPrefix(host, "www.")
	port := u.Port()
	if (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		port = ""
	}
	return site{host, port}, true
}

func isRegistrable(host string) bool {
	if net.ParseIP(host) != nil || host == "localhost" || sharedHosts[host] {
		return false
	}
	l := strings.Split(host, ".")
	switch {
	case len(l) == 2:
		return true
	case len(l) == 3:
		return twoPartSuffixes[l[1]+"."+l[2]]
	}
	return false
}

// matchLogin tells whether a saved login (its URL field) may be offered on the
// page the user is looking at: the same site, or a subdomain of a saved
// registrable domain (accounts.google.com for google.com). Anything else, such as
// google.com.evil.example or a different port, does not match.
func matchLogin(pageURL, savedURL string) bool {
	pg, ok1 := parseSite(pageURL, true)
	sv, ok2 := parseSite(savedURL, false)
	if !ok1 || !ok2 {
		return false
	}
	if sv.port != "" && sv.port != pg.port {
		return false
	}
	if pg.host == sv.host {
		return sv.port != "" || pg.port == ""
	}
	return pg.port == "" && isRegistrable(sv.host) && strings.HasSuffix(pg.host, "."+sv.host)
}

func userField(s *vault.Secret) string {
	for _, f := range s.Fields {
		switch strings.ToLower(strings.TrimSpace(f.Name)) {
		case "usuário", "usuario", "user", "username", "e-mail", "email", "login":
			if f.Value != "" {
				return f.Value
			}
		}
	}
	return ""
}

func urlField(s *vault.Secret) string {
	for _, f := range s.Fields {
		switch strings.ToLower(strings.TrimSpace(f.Name)) {
		case "url", "site", "link", "website":
			if f.Value != "" {
				return f.Value
			}
		}
	}
	return ""
}

// ---------- pairing ----------

type extState struct {
	code    string
	expires time.Time
	tries   int
	lastUse map[string]time.Time
}

func (s *Server) newExtCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%08d", n.Int64())
	s.mu.Lock()
	s.ext.code, s.ext.expires, s.ext.tries = code, time.Now().Add(extCodeTTL), 0
	s.mu.Unlock()
	return code, nil
}

// extCodeUI creates a pairing code (after re-confirming the identity).
func (s *Server) extCodeUI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method != "POST" || s.needReauth(w) {
		return
	}
	code, err := s.newExtCode()
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"code": code, "expires_in": int(extCodeTTL.Seconds())})
}

func (s *Server) extListUI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	type row struct {
		ID        string    `json:"id"`
		Name      string    `json:"name"`
		Origin    string    `json:"origin"`
		CreatedAt time.Time `json:"created_at"`
		LastUse   time.Time `json:"last_use"` // zero = ainda sem uso
		Kind      string    `json:"kind"`     // chromium (Chrome, Edge, Brave) ou firefox
	}
	out := []row{}
	s.mu.Lock()
	last := s.ext.lastUse
	s.mu.Unlock()
	_ = v.View(func(d *vault.Data) error {
		for _, e := range d.Settings.Extensions {
			use := e.LastUse
			if t := last[e.ID]; t.After(use) {
				use = t // o horário em memória é mais preciso que o gravado (no máximo 1 h de defasagem)
			}
			kind := "chromium"
			if strings.HasPrefix(e.Origin, "moz-extension://") {
				kind = "firefox"
			}
			out = append(out, row{e.ID, e.Name, e.Origin, e.CreatedAt, use, kind})
		}
		return nil
	})
	writeJSON(w, out)
}

func (s *Server) extRevokeUI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ ID string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		list := d.Settings.Extensions[:0:0]
		found := false
		for _, e := range d.Settings.Extensions {
			if e.ID == in.ID {
				found = true
				continue
			}
			list = append(list, e)
		}
		if !found {
			return errors.New("extensão não encontrada")
		}
		d.Settings.Extensions = list
		d.Log("ext.revoke", in.ID)
		return nil
	}))
	s.mu.Lock()
	delete(s.ext.lastUse, in.ID)
	s.mu.Unlock()
}

// cleanExtName normaliza o nome dado a um navegador pareado (1 a 60 caracteres, sem controles).
func cleanExtName(name string) (string, bool) {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name))
	if name == "" || len([]rune(name)) > 60 {
		return "", false
	}
	return name, true
}

// uniqueExtName evita dois navegadores com o mesmo nome: acrescenta « (2)», « (3)»... Chamar dentro do Update.
func uniqueExtName(list []vault.ExtPair, name, exceptID string) string {
	taken := func(n string) bool {
		for _, e := range list {
			if e.ID != exceptID && strings.EqualFold(e.Name, n) {
				return true
			}
		}
		return false
	}
	if !taken(name) {
		return name
	}
	for i := 2; ; i++ {
		if n := fmt.Sprintf("%s (%d)", name, i); !taken(n) {
			return n
		}
	}
}

// extRenameUI dá outro nome a um navegador já pareado (para distingui-lo na lista).
func (s *Server) extRenameUI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ ID, Name string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	name, ok := cleanExtName(in.Name)
	if !ok {
		jsonErr(w, 400, "nome inválido (1 a 60 caracteres)")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		for i := range d.Settings.Extensions {
			if d.Settings.Extensions[i].ID == in.ID {
				d.Settings.Extensions[i].Name = uniqueExtName(d.Settings.Extensions, name, in.ID)
				d.Log("ext.rename", in.ID)
				return nil
			}
		}
		return errors.New("extensão não encontrada")
	}))
}

// ---------- calls made by the extension ----------

// extGuard checks the Origin and decodes the body. It returns false after replying.
func (s *Server) extGuard(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Method != http.MethodPost || !isExtOrigin(r.Header.Get("Origin")) {
		jsonErr(w, http.StatusForbidden, "origem inválida")
		return false
	}
	if readJSON(r, dst) != nil {
		jsonErr(w, 400, "requisição inválida")
		return false
	}
	return true
}

// extStatus reports whether the vault is open, and whether the token is valid.
func (s *Server) extStatus(w http.ResponseWriter, r *http.Request) {
	var in struct{}
	if !s.extGuard(w, r, &in) {
		return
	}
	s.mu.Lock()
	v := s.v
	s.mu.Unlock()
	out := map[string]any{"unlocked": v != nil, "version": s.Version, "vault": strings.TrimSuffix(baseName(s.Path), ".db")}
	if v != nil {
		_, ok := s.extToken(r, v)
		out["paired"] = ok
	}
	writeJSON(w, out)
}

func baseName(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// extToken validates the bearer token and returns the pairing it belongs to.
func (s *Server) extToken(r *http.Request, v *vault.Vault) (vault.ExtPair, bool) {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if len(tok) < 32 {
		return vault.ExtPair{}, false
	}
	h := sha256hex(tok)
	origin := r.Header.Get("Origin")
	var got vault.ExtPair
	ok := false
	_ = v.View(func(d *vault.Data) error {
		for _, e := range d.Settings.Extensions {
			// no early exit: the comparison time must not depend on which pairing matches
			if subtle.ConstantTimeCompare([]byte(e.TokenHash), []byte(h)) == 1 && subtle.ConstantTimeCompare([]byte(e.Origin), []byte(origin)) == 1 {
				got, ok = e, true
			}
		}
		return nil
	})
	return got, ok
}

func (s *Server) extPair(w http.ResponseWriter, r *http.Request) {
	var in struct{ Code, Name string }
	if !s.extGuard(w, r, &in) {
		return
	}
	s.mu.Lock()
	v := s.v
	valid := v != nil && s.ext.code != "" && time.Now().Before(s.ext.expires)
	if valid {
		s.ext.tries++
		if s.ext.tries > extMaxTries {
			s.ext.code = "" // too many guesses: the code dies
			valid = false
		}
	}
	match := valid && subtle.ConstantTimeCompare([]byte(strings.TrimSpace(in.Code)), []byte(s.ext.code)) == 1
	if match {
		s.ext.code = "" // single use
	}
	s.mu.Unlock()
	if !match {
		jsonErr(w, http.StatusForbidden, "código inválido ou expirado")
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 60 {
		name = "Extensão do navegador"
	}
	token := randHex(32)
	pair := vault.ExtPair{ID: randHex(6), Name: name, Origin: r.Header.Get("Origin"), TokenHash: sha256hex(token), CreatedAt: time.Now().UTC()}
	err := v.Update(func(d *vault.Data) error {
		if len(d.Settings.Extensions) >= 10 {
			return errors.New("extensões demais pareadas (máximo 10): remova alguma no app")
		}
		pair.Name = uniqueExtName(d.Settings.Extensions, pair.Name, "")
		d.Settings.Extensions = append(d.Settings.Extensions, pair)
		d.Log("ext.pair", name+" "+pair.Origin)
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"token": token, "id": pair.ID})
}

type extLogin struct {
	Key  string `json:"key"`
	User string `json:"user"`
	URL  string `json:"url"`
	TOTP bool   `json:"totp,omitempty"`
}

// extLogins lists the saved logins that match the address of the open tab.
func (s *Server) extLogins(w http.ResponseWriter, r *http.Request) {
	var in struct{ URL string }
	if !s.extGuard(w, r, &in) {
		return
	}
	v, ok := s.extAuth(w, r)
	if !ok {
		return
	}
	out := []extLogin{}
	_ = v.View(func(d *vault.Data) error {
		p := d.Projects[pwProject]
		if p == nil {
			return nil
		}
		for _, k := range vault.SortedKeys(p.Secrets) {
			sec := p.Secrets[k]
			if sec.Kind == "login" && matchLogin(in.URL, urlField(sec)) {
				out = append(out, extLogin{k, userField(sec), urlField(sec), sec.TOTP != ""})
			}
		}
		return nil
	})
	writeJSON(w, map[string]any{"logins": out})
}

// extFill hands over the user name and password of one login, only if its saved
// address matches the page that asks for it.
func (s *Server) extFill(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key, URL string }
	if !s.extGuard(w, r, &in) {
		return
	}
	v, ok := s.extAuth(w, r)
	if !ok {
		return
	}
	var user, pass string
	found := false
	err := v.Update(func(d *vault.Data) error {
		p := d.Projects[pwProject]
		if p == nil || p.Secrets[in.Key] == nil {
			return errors.New("senha não encontrada")
		}
		sec := p.Secrets[in.Key]
		if sec.Kind != "login" || !matchLogin(in.URL, urlField(sec)) {
			return errors.New("esta senha não é deste site")
		}
		user, pass, found = userField(sec), sec.Value, true
		if pg, ok := parseSite(in.URL, true); ok {
			d.Log("ext.fill", pg.host+" ← "+in.Key)
		}
		return nil
	})
	if err != nil || !found {
		msg := "não foi possível preencher"
		if err != nil {
			msg = err.Error()
		}
		jsonErr(w, http.StatusForbidden, msg)
		return
	}
	s.mu.Lock()
	s.lastSeen = time.Now() // using the extension is activity: keeps the vault from auto-locking mid-use
	s.mu.Unlock()
	writeJSON(w, map[string]any{"user": user, "password": pass})
}

// extAuth requires an unlocked vault and a valid token from the paired origin.
func (s *Server) extAuth(w http.ResponseWriter, r *http.Request) (*vault.Vault, bool) {
	s.mu.Lock()
	v := s.v
	s.mu.Unlock()
	if v == nil {
		jsonErr(w, http.StatusUnauthorized, "cofre travado")
		return nil, false
	}
	pair, ok := s.extToken(r, v)
	if !ok {
		jsonErr(w, http.StatusUnauthorized, "extensão não pareada")
		return nil, false
	}
	s.mu.Lock()
	if s.ext.lastUse == nil {
		s.ext.lastUse = map[string]time.Time{}
	}
	now := time.Now()
	s.ext.lastUse[pair.ID] = now
	s.mu.Unlock()
	if pair.LastUse.IsZero() || now.Sub(pair.LastUse) > extPersistUseEvery {
		_ = v.Update(func(d *vault.Data) error { // no máximo uma gravação por hora e por navegador
			for i := range d.Settings.Extensions {
				if d.Settings.Extensions[i].ID == pair.ID {
					d.Settings.Extensions[i].LastUse = now.UTC()
				}
			}
			return nil
		})
	}
	return v, true
}

// extTOTP returns the current 2FA code of a login, only for a matching page.
func (s *Server) extTOTP(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key, URL string }
	if !s.extGuard(w, r, &in) {
		return
	}
	v, ok := s.extAuth(w, r)
	if !ok {
		return
	}
	var seed string
	_ = v.View(func(d *vault.Data) error {
		if p := d.Projects[pwProject]; p != nil && p.Secrets[in.Key] != nil {
			sec := p.Secrets[in.Key]
			if sec.Kind == "login" && matchLogin(in.URL, urlField(sec)) {
				seed = sec.TOTP
			}
		}
		return nil
	})
	if seed == "" {
		jsonErr(w, http.StatusForbidden, "sem código 2FA para este site")
		return
	}
	code, left, err := vault.TOTPCode(seed, time.Now())
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"code": code, "left": left})
}

// extSave stores a login typed on the open page, or updates the password of an
// existing one (only when the user confirmed it in the extension).
func (s *Server) extSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL, User, Password string
		Update              bool
	}
	if !s.extGuard(w, r, &in) {
		return
	}
	v, ok := s.extAuth(w, r)
	if !ok {
		return
	}
	pg, okp := parseSite(in.URL, true)
	if !okp || in.Password == "" || len(in.Password) > 1024 || len(in.User) > 256 {
		jsonErr(w, 400, "não há login para salvar nesta página")
		return
	}
	status, key := "created", ""
	err := v.Update(func(d *vault.Data) error {
		if p := d.Projects[pwProject]; p != nil {
			for _, k := range vault.SortedKeys(p.Secrets) {
				sec := p.Secrets[k]
				if sec.Kind == "login" && matchLogin(in.URL, urlField(sec)) && strings.EqualFold(userField(sec), in.User) {
					key = k
					if sec.Value == in.Password {
						status = "same"
						return nil
					}
					if !in.Update {
						status = "exists"
						return nil
					}
					status = "updated"
					d.Log("ext.update", k)
					return d.SetSecret(pwProject, k, in.Password)
				}
			}
		}
		name := pg.host
		if _, err := d.EnsureProject(pwProject); err != nil {
			return err
		}
		p := d.Projects[pwProject]
		for i := 2; p.Secrets[name] != nil; i++ {
			name = fmt.Sprintf("%s-%d", pg.host, i)
		}
		if err := d.SetSecret(pwProject, name, in.Password); err != nil {
			return err
		}
		u, _ := url.Parse(in.URL)
		fields := []vault.Field{{Name: "URL", Value: u.Scheme + "://" + u.Host}}
		if in.User != "" {
			fields = append([]vault.Field{{Name: "usuário", Value: in.User}}, fields...)
		}
		sec := p.Secrets[name]
		sec.Kind, sec.Fields = "login", fields
		key = name
		d.Log("ext.save", pg.host+" → "+name)
		return nil
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"status": status, "key": key})
}

// extUpdate troca a senha de UMA conta escolhida pela pessoa, depois de ela ter trocado a senha no site.
// Só mexe na conta cujo endereço combina com a página (as outras contas do site ficam como estão).
// Se a «senha atual» digitada no site não bate com a guardada, devolve «mismatch» sem alterar nada,
// a menos que Force: ajuda a perceber que a conta escolhida não é a certa. A senha nunca vai para a auditoria.
func (s *Server) extUpdate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL, Key, Password, Current string
		Force                       bool
	}
	if !s.extGuard(w, r, &in) {
		return
	}
	v, ok := s.extAuth(w, r)
	if !ok {
		return
	}
	if _, okp := parseSite(in.URL, true); !okp || in.Password == "" || len(in.Password) > 1024 || len(in.Current) > 1024 || in.Key == "" {
		jsonErr(w, 400, "não há senha para atualizar nesta página")
		return
	}
	status := "updated"
	var user string
	err := v.Update(func(d *vault.Data) error {
		p := d.Projects[pwProject]
		var sec *vault.Secret
		if p != nil {
			sec = p.Secrets[in.Key]
		}
		if sec == nil || sec.Kind != "login" {
			return errExtNotFound
		}
		if !matchLogin(in.URL, urlField(sec)) {
			return errExtWrongSite
		}
		user = userField(sec)
		if sec.Value == in.Password {
			status = "same"
			return nil
		}
		if in.Current != "" && in.Current != sec.Value && !in.Force {
			status = "mismatch"
			return nil
		}
		d.Log("ext.update", in.Key)
		return d.SetSecret(pwProject, in.Key, in.Password)
	})
	switch {
	case errors.Is(err, errExtNotFound):
		jsonErr(w, 404, "conta não encontrada")
	case errors.Is(err, errExtWrongSite):
		jsonErr(w, 403, "esta conta não é deste site")
	case err != nil:
		jsonErr(w, 400, err.Error())
	default:
		writeJSON(w, map[string]any{"status": status, "key": in.Key, "user": user})
	}
}

var (
	errExtNotFound  = errors.New("conta não encontrada")
	errExtWrongSite = errors.New("esta conta não é deste site")
)

const pwProject = "Senhas"
