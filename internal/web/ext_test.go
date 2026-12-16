package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

func TestMatchLogin(t *testing.T) {
	cases := []struct {
		page, saved string
		want        bool
	}{
		{"https://mail.google.com/mail/u/0", "https://mail.google.com", true},
		{"https://www.instagram.com/accounts/login", "instagram.com", true},
		{"https://instagram.com/", "https://www.instagram.com", true},
		{"https://accounts.google.com/signin", "google.com", true},           // subdomain of a registrable domain
		{"https://app.empresa.com.br/login", "https://empresa.com.br", true}, // two-part suffix
		{"https://google.com.evil.example/", "google.com", false},            // look-alike
		{"https://evilgoogle.com/", "google.com", false},                     // not a subdomain
		{"https://google.com@evil.example/", "google.com", false},
		{"http://instagram.com/", "instagram.com", false}, // never on plain http
		{"http://localhost:3000/", "http://localhost:3000", true},
		{"http://localhost:4000/", "http://localhost:3000", false}, // another port
		{"https://a.github.io/", "github.io", false},               // shared hosting: siblings belong to other people
		{"https://x.rh.empresa.local/", "rh.empresa.local", false},
		{"https://rh.empresa.local/", "rh.empresa.local", true},
		{"https://empresa.local/", "rh.empresa.local", false}, // saved is deeper than the page
		{"https://example.com:8443/", "example.com", false},   // page port differs
		{"chrome://settings", "settings", false},
		{"", "google.com", false},
		{"https://google.com", "", false},
	}
	for _, c := range cases {
		if got := matchLogin(c.page, c.saved); got != c.want {
			t.Errorf("matchLogin(%q, %q) = %v, want %v", c.page, c.saved, got, c.want)
		}
	}
}

type testSrv struct {
	t *testing.T
	s *Server
	h http.Handler
}

func newTestSrv(t *testing.T) *testSrv {
	t.Helper()
	s := New(filepath.Join(t.TempDir(), "v.db"), time.Hour)
	s.host = "127.0.0.1:47821"
	s.KDF = vault.KDFParams{Time: 1, MemoryKiB: 8, Threads: 1}
	return &testSrv{t, s, s.handler()}
}

func (ts *testSrv) do(path, origin, token string, cookie *http.Cookie, body any) (*httptest.ResponseRecorder, map[string]any) {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(b))
	req.Host = "127.0.0.1:47821"
	req.Header.Set("X-Ferrolho", "1")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rr := httptest.NewRecorder()
	ts.h.ServeHTTP(rr, req)
	var out map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	return rr, out
}

func TestExtensionPairingAndFill(t *testing.T) {
	ts := newTestSrv(t)
	const ext = "chrome-extension://abcdefghijklmnop"
	const pw = "Correct-Horse-Battery-Staple-42!"

	rr, _ := ts.do("/api/setup", "http://127.0.0.1:47821", "", nil, map[string]any{"Password": pw})
	if rr.Code != 200 {
		t.Fatalf("setup: %d %s", rr.Code, rr.Body)
	}
	var cookie *http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == "ferrolho_session" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("no session cookie")
	}
	// a saved login
	ts.s.mu.Lock()
	v := ts.s.v
	ts.s.mu.Unlock()
	if err := v.Update(func(d *vault.Data) error {
		if err := d.SetSecret(pwProject, "Instagram", "s3cr3t-pass"); err != nil {
			return err
		}
		return d.SetMeta(pwProject, "", "Instagram", vault.MetaUpdate{Kind: "login", Fields: []vault.Field{{Name: "usuário", Value: "meu_user"}, {Name: "URL", Value: "https://www.instagram.com"}}})
	}); err != nil {
		t.Fatal(err)
	}

	// 1. a web page (https origin) can never use /ext/
	if rr, _ := ts.do("/ext/status", "https://evil.example", "", nil, map[string]any{}); rr.Code != 403 {
		t.Fatalf("web origin must be refused, got %d", rr.Code)
	}
	// 2. no pairing yet: status says unpaired, logins/fill refused
	if _, out := ts.do("/ext/status", ext, "", nil, map[string]any{}); out["unlocked"] != true || out["paired"] != false {
		t.Fatalf("status before pairing: %v", out)
	}
	if rr, _ := ts.do("/ext/logins", ext, strings.Repeat("a", 64), nil, map[string]any{"URL": "https://instagram.com"}); rr.Code != 401 {
		t.Fatalf("unpaired logins must be 401, got %d", rr.Code)
	}
	// 3. wrong code, then the right one (single use)
	ts.do("/api/ext/code", "http://127.0.0.1:47821", "", cookie, map[string]any{})
	ts.s.mu.Lock()
	code := ts.s.ext.code
	ts.s.mu.Unlock()
	if code == "" {
		t.Fatal("no code generated")
	}
	if rr, _ := ts.do("/ext/pair", ext, "", nil, map[string]any{"Code": "00000000", "Name": "x"}); rr.Code != 403 {
		t.Fatalf("wrong code must be refused, got %d", rr.Code)
	}
	rr, out := ts.do("/ext/pair", ext, "", nil, map[string]any{"Code": code, "Name": "Chrome"})
	tok, _ := out["token"].(string)
	if rr.Code != 200 || len(tok) < 32 {
		t.Fatalf("pair: %d %v", rr.Code, out)
	}
	if rr, _ := ts.do("/ext/pair", ext, "", nil, map[string]any{"Code": code, "Name": "again"}); rr.Code != 403 {
		t.Fatal("a code must work only once")
	}
	// 4. the token works only from the paired origin
	if rr, _ := ts.do("/ext/logins", "chrome-extension://otherextension", tok, nil, map[string]any{"URL": "https://instagram.com"}); rr.Code != 401 {
		t.Fatalf("token from another extension must be refused, got %d", rr.Code)
	}
	_, out = ts.do("/ext/logins", ext, tok, nil, map[string]any{"URL": "https://instagram.com/login"})
	logins, _ := out["logins"].([]any)
	if len(logins) != 1 {
		t.Fatalf("expected 1 login, got %v", out)
	}
	if _, out = ts.do("/ext/logins", ext, tok, nil, map[string]any{"URL": "https://instagram.com.evil.example/"}); len(out["logins"].([]any)) != 0 {
		t.Fatal("look-alike site must get nothing")
	}
	// 5. fill: right site gives the password, wrong site is refused
	rr, out = ts.do("/ext/fill", ext, tok, nil, map[string]any{"Key": "Instagram", "URL": "https://www.instagram.com/"})
	if rr.Code != 200 || out["password"] != "s3cr3t-pass" || out["user"] != "meu_user" {
		t.Fatalf("fill: %d %v", rr.Code, out)
	}
	if rr, out = ts.do("/ext/fill", ext, tok, nil, map[string]any{"Key": "Instagram", "URL": "https://instagram.evil.example/"}); rr.Code != 403 || out["password"] != nil {
		t.Fatalf("fill on a wrong site must be refused, got %d %v", rr.Code, out)
	}
	// 6. locked vault: nothing is served
	ts.s.lock()
	if rr, _ := ts.do("/ext/fill", ext, tok, nil, map[string]any{"Key": "Instagram", "URL": "https://instagram.com"}); rr.Code != 401 {
		t.Fatalf("locked vault must be 401, got %d", rr.Code)
	}
}

func TestExtensionSaveAndTOTP(t *testing.T) {
	ts := newTestSrv(t)
	const ext = "chrome-extension://abcdefghijklmnop"
	rr, _ := ts.do("/api/setup", "http://127.0.0.1:47821", "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"})
	var cookie *http.Cookie
	for _, c := range rr.Result().Cookies() {
		cookie = c
	}
	ts.do("/api/ext/code", "http://127.0.0.1:47821", "", cookie, map[string]any{})
	ts.s.mu.Lock()
	code, v := ts.s.ext.code, ts.s.v
	ts.s.mu.Unlock()
	_, out := ts.do("/ext/pair", ext, "", nil, map[string]any{"Code": code, "Name": "T"})
	tok := out["token"].(string)

	save := func(pass string, upd bool) string {
		rr, o := ts.do("/ext/save", ext, tok, nil, map[string]any{"URL": "https://loja.exemplo.com/login", "User": "ana@x.com", "Password": pass, "Update": upd})
		if rr.Code != 200 {
			t.Fatalf("save: %d %s", rr.Code, rr.Body)
		}
		return o["status"].(string)
	}
	if s := save("senha-1-Forte!", false); s != "created" {
		t.Fatal(s)
	}
	if s := save("senha-1-Forte!", false); s != "same" {
		t.Fatal(s)
	}
	if s := save("senha-2-Forte!", false); s != "exists" {
		t.Fatal("must ask before overwriting, got", s)
	}
	if s := save("senha-2-Forte!", true); s != "updated" {
		t.Fatal(s)
	}
	_, o := ts.do("/ext/fill", ext, tok, nil, map[string]any{"Key": "loja.exemplo.com", "URL": "https://loja.exemplo.com/"})
	if o["password"] != "senha-2-Forte!" || o["user"] != "ana@x.com" {
		t.Fatalf("saved login not usable: %v", o)
	}
	// http pages can never save
	if rr, _ := ts.do("/ext/save", ext, tok, nil, map[string]any{"URL": "http://loja.exemplo.com/", "Password": "x"}); rr.Code != 400 {
		t.Fatalf("http save must be refused, got %d", rr.Code)
	}
	// 2FA code only for a matching page
	_ = v.Update(func(d *vault.Data) error {
		d.Projects[pwProject].Secrets["loja.exemplo.com"].TOTP = "JBSWY3DPEHPK3PXP"
		return nil
	})
	if rr, o := ts.do("/ext/totp", ext, tok, nil, map[string]any{"Key": "loja.exemplo.com", "URL": "https://loja.exemplo.com/"}); rr.Code != 200 || len(o["code"].(string)) != 6 {
		t.Fatalf("totp: %d %v", rr.Code, o)
	}
	if rr, _ := ts.do("/ext/totp", ext, tok, nil, map[string]any{"Key": "loja.exemplo.com", "URL": "https://evil.example/"}); rr.Code != 403 {
		t.Fatalf("totp on wrong site must be 403, got %d", rr.Code)
	}
}

func TestFirefoxExtensionOrigin(t *testing.T) {
	if !isExtOrigin("moz-extension://3f2c1a9e-0000-4000-8000-123456789abc") || isExtOrigin("https://evil.example") {
		t.Fatal("isExtOrigin deve aceitar moz-extension:// e recusar origens web")
	}
	ts := newTestSrv(t)
	const ff = "moz-extension://3f2c1a9e-0000-4000-8000-123456789abc"
	if rr, _ := ts.do("/ext/logins", ff, strings.Repeat("a", 64), nil, map[string]any{"URL": "https://instagram.com"}); rr.Code != 401 {
		t.Fatalf("Firefox sem pareamento deve receber 401, veio %d", rr.Code)
	}
}

func TestImportManagerPreviewAndModes(t *testing.T) {
	ts := newTestSrv(t)
	const origin = "http://127.0.0.1:47821"
	rr, _ := ts.do("/api/setup", origin, "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"})
	var cookie *http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == "ferrolho_session" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("sem sessão")
	}
	csv := func(pw string) string {
		return "name,url,username,password\nGitHub,https://github.com,ana@x.com," + pw + "\n"
	}
	imp := func(extra map[string]any) map[string]any {
		body := map[string]any{"format": "csv", "text": csv("velha"), "project": "Senhas"}
		for k, v := range extra {
			body[k] = v
		}
		_, out := ts.do("/api/import-manager", origin, "", cookie, body)
		return out
	}
	if out := imp(nil); out["new"] != float64(1) || out["added"] != float64(1) {
		t.Fatalf("primeira importação: %v", out)
	}
	// mesma conta, outra senha, em simulação: lista o conflito e não grava
	out := imp(map[string]any{"text": csv("nova"), "dry_run": true})
	list, _ := out["list"].([]any)
	if out["conflicts"] != float64(1) || len(list) != 1 || out["dry_run"] != true {
		t.Fatalf("preview: %v", out)
	}
	if strings.Contains(fmt.Sprint(out), "nova") || strings.Contains(fmt.Sprint(out), "velha") {
		t.Fatal("a resposta não pode conter senhas")
	}
	if out := imp(map[string]any{"text": csv("nova"), "dry_run": true}); out["conflicts"] != float64(1) {
		t.Fatalf("a simulação não deve gravar: %v", out)
	}
	if out := imp(map[string]any{"text": csv("nova"), "on_duplicate": "update"}); out["updated"] != float64(1) {
		t.Fatalf("update: %v", out)
	}
	if out := imp(map[string]any{"text": csv("nova"), "on_duplicate": "bogus"}); out["error"] == nil && out["updated"] != nil {
		t.Fatalf("modo inválido deveria falhar: %v", out)
	}
}

func TestExtensionUpdateChosenAccount(t *testing.T) {
	ts := newTestSrv(t)
	const ext = "chrome-extension://abcdefghijklmnop"
	rr, _ := ts.do("/api/setup", "http://127.0.0.1:47821", "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"})
	var cookie *http.Cookie
	for _, c := range rr.Result().Cookies() {
		cookie = c
	}
	ts.do("/api/ext/code", "http://127.0.0.1:47821", "", cookie, map[string]any{})
	ts.s.mu.Lock()
	code, v := ts.s.ext.code, ts.s.v
	ts.s.mu.Unlock()
	_, out := ts.do("/ext/pair", ext, "", nil, map[string]any{"Code": code, "Name": "T"})
	tok := out["token"].(string)

	// duas contas do mesmo site e uma de outro site (senhas fictícias)
	mk := func(name, user, site, pass string) {
		if err := v.Update(func(d *vault.Data) error {
			if _, err := d.EnsureProject(pwProject); err != nil {
				return err
			}
			if err := d.SetSecret(pwProject, name, pass); err != nil {
				return err
			}
			sec := d.Projects[pwProject].Secrets[name]
			sec.Kind, sec.Fields = "login", []vault.Field{{Name: "usuário", Value: user}, {Name: "URL", Value: site}}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	mk("loja-ana", "ana@x.com", "https://loja.exemplo.com", "ana-antiga-1!")
	mk("loja-bia", "bia@x.com", "https://loja.exemplo.com", "bia-antiga-2!")
	mk("banco", "ana@x.com", "https://banco.exemplo.com", "banco-antiga-3!")
	upd := func(m map[string]any) (int, map[string]any) {
		m["URL"] = "https://loja.exemplo.com/conta/senha"
		rr, o := ts.do("/ext/update", ext, tok, nil, m)
		return rr.Code, o
	}
	val := func(k string) string {
		var s string
		_ = v.View(func(d *vault.Data) error { s = d.Projects[pwProject].Secrets[k].Value; return nil })
		return s
	}

	// a senha atual digitada no site não bate com a conta escolhida: nada muda até confirmar
	if c, o := upd(map[string]any{"Key": "loja-ana", "Password": "ana-nova-9!", "Current": "bia-antiga-2!"}); c != 200 || o["status"] != "mismatch" || val("loja-ana") != "ana-antiga-1!" {
		t.Fatalf("mismatch: %d %v", c, o)
	}
	// com a atual certa, atualiza só a conta escolhida
	if c, o := upd(map[string]any{"Key": "loja-ana", "Password": "ana-nova-9!", "Current": "ana-antiga-1!"}); c != 200 || o["status"] != "updated" || o["user"] != "ana@x.com" {
		t.Fatalf("update: %d %v", c, o)
	}
	if val("loja-ana") != "ana-nova-9!" || val("loja-bia") != "bia-antiga-2!" || val("banco") != "banco-antiga-3!" {
		t.Fatal("só a conta escolhida pode mudar")
	}
	// repetir a mesma senha: sem mudança; forçar passa por cima do aviso
	if _, o := upd(map[string]any{"Key": "loja-ana", "Password": "ana-nova-9!"}); o["status"] != "same" {
		t.Fatalf("same: %v", o)
	}
	if _, o := upd(map[string]any{"Key": "loja-bia", "Password": "bia-nova-8!", "Current": "outra-coisa", "Force": true}); o["status"] != "updated" || val("loja-bia") != "bia-nova-8!" {
		t.Fatalf("force: %v", o)
	}
	// conta de outro site, conta inexistente, senha vazia: recusados e sem alteração
	if c, _ := upd(map[string]any{"Key": "banco", "Password": "x-qualquer-1!"}); c != 403 || val("banco") != "banco-antiga-3!" {
		t.Fatalf("outro site: %d", c)
	}
	if c, _ := upd(map[string]any{"Key": "nao-existe", "Password": "x-qualquer-1!"}); c != 404 {
		t.Fatalf("inexistente: %d", c)
	}
	if c, _ := upd(map[string]any{"Key": "loja-ana", "Password": ""}); c != 400 {
		t.Fatalf("vazia: %d", c)
	}
	if rr, _ := ts.do("/ext/update", ext, tok, nil, map[string]any{"URL": "http://loja.exemplo.com/", "Key": "loja-ana", "Password": "x-qualquer-1!"}); rr.Code != 400 {
		t.Fatalf("http: %d", rr.Code)
	}
	// sem token / origem web: recusado
	if rr, _ := ts.do("/ext/update", ext, "", nil, map[string]any{"URL": "https://loja.exemplo.com/", "Key": "loja-ana", "Password": "x-qualquer-1!"}); rr.Code != 401 {
		t.Fatalf("sem token: %d", rr.Code)
	}
	if rr, _ := ts.do("/ext/update", "https://evil.example", tok, nil, map[string]any{"URL": "https://loja.exemplo.com/", "Key": "loja-ana", "Password": "x-qualquer-1!"}); rr.Code != 403 {
		t.Fatalf("origem web: %d", rr.Code)
	}
	// a auditoria registra a conta, nunca as senhas
	var log string
	_ = v.View(func(d *vault.Data) error { b, _ := json.Marshal(d.Audit); log = string(b); return nil })
	if !strings.Contains(log, "ext.update") {
		t.Error("auditoria sem ext.update")
	}
	for _, p := range []string{"ana-nova-9!", "bia-nova-8!", "ana-antiga-1!", "bia-antiga-2!"} {
		if strings.Contains(log, p) {
			t.Fatalf("auditoria não pode conter senhas: %s", p)
		}
	}
}
