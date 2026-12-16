package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testRemote = "mac.tail1234.ts.net"

// req envia uma requisição já com o Host escolhido e devolve a resposta.
func (ts *testSrv) req(method, path, host, origin string, hdr map[string]string, cookie *http.Cookie, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	r.Host = host
	r.Header.Set("X-Ferrolho", "1")
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	rr := httptest.NewRecorder()
	ts.h.ServeHTTP(rr, r)
	return rr
}

func TestValidRemoteHost(t *testing.T) {
	for _, ok := range []string{"mac.tail1234.ts.net", "meu-mac.tail-abc.ts.net"} {
		if !ValidRemoteHost(ok) {
			t.Errorf("%q deveria ser válido", ok)
		}
	}
	for _, bad := range []string{"", "example.com", "ts.net", "evil.ts.net.example.com", "a b.ts.net", "mac.ts.net:443", "https://mac.ts.net", "-x.ts.net", "127.0.0.1"} {
		if ValidRemoteHost(bad) {
			t.Errorf("%q deveria ser recusado", bad)
		}
	}
}

func TestRemoteOffRejectsTailscaleHost(t *testing.T) {
	ts := newTestSrv(t) // RemoteHost vazio
	if rr := ts.req("GET", "/", testRemote, "", nil, nil, nil); rr.Code != 403 {
		t.Fatalf("sem acesso remoto o nome .ts.net deve ser recusado, veio %d", rr.Code)
	}
}

func TestRemoteProfile(t *testing.T) {
	ts := newTestSrv(t)
	ts.s.RemoteHost = testRemote

	// o local continua funcionando
	if rr := ts.req("GET", "/", "127.0.0.1:47821", "", nil, nil, nil); rr.Code != 200 {
		t.Fatalf("local: %d", rr.Code)
	}
	// a interface e o manifesto do PWA abrem pelo nome remoto
	for _, p := range []string{"/", "/app.js", "/manifest.webmanifest", "/icon-512.png"} {
		if rr := ts.req("GET", p, testRemote, "", nil, nil, nil); rr.Code != 200 {
			t.Fatalf("GET %s remoto: %d", p, rr.Code)
		}
	}
	if rr := ts.req("GET", "/manifest.webmanifest", testRemote, "", nil, nil, nil); rr.Header().Get("Content-Type") != "application/manifest+json" {
		t.Fatalf("tipo do manifesto: %q", rr.Header().Get("Content-Type"))
	}
	if rr := ts.req("GET", "/manifest.webmanifest", testRemote, "", nil, nil, nil); !strings.Contains(rr.Header().Get("Content-Security-Policy"), "manifest-src 'self'") || rr.Header().Get("Strict-Transport-Security") == "" {
		t.Fatalf("cabeçalhos: %v", rr.Header())
	}
	// Host parecido é recusado
	for _, h := range []string{"evil.ts.net", testRemote + ":8080", "x." + testRemote} {
		if rr := ts.req("GET", "/", h, "", nil, nil, nil); rr.Code != 403 {
			t.Fatalf("Host %q deveria ser recusado, veio %d", h, rr.Code)
		}
	}
	// rotas fora do perfil restrito
	for _, p := range []string{"/api/export", "/api/backups", "/api/vaults/handover", "/api/security", "/ext/status", "/ext/logins",
		"/api/unlock-touchid", "/api/unlock-hello", "/api/unlock-recovery", "/api/fido/enable",
		"/api/connectors", "/api/render/key", "/api/attachment", "/api/import-manager", "/api/quit", "/api/ext/code"} {
		if rr := ts.req("POST", p, testRemote, "https://"+testRemote, nil, nil, map[string]any{}); rr.Code != 403 {
			t.Errorf("%s deveria ser bloqueado no acesso remoto, veio %d", p, rr.Code)
		}
	}
	// troca segura liberada (não lê nada do cofre); o que gera ou tira dados em massa continua bloqueado
	for _, p := range []string{"/api/share/address", "/api/share/send", "/api/share/preview", "/api/share/receive"} {
		if !remoteAllowed(httptest.NewRequest("POST", p, nil)) {
			t.Errorf("%s deveria estar liberado no perfil restrito", p)
		}
	}
	for _, p := range []string{"/api/export", "/api/backups", "/api/vaults/handover", "/api/import-manager", "/api/connectors", "/api/security", "/api/share"} {
		if remoteAllowed(httptest.NewRequest("POST", p, nil)) {
			t.Errorf("%s deveria continuar bloqueado no perfil restrito", p)
		}
	}
	// Origin: precisa ser https do mesmo nome
	if rr := ts.req("POST", "/api/unlock", testRemote, "http://"+testRemote, nil, nil, map[string]any{"Password": "x"}); rr.Code != 403 {
		t.Fatalf("origem http no acesso remoto deve ser recusada, veio %d", rr.Code)
	}
	if rr := ts.req("POST", "/api/unlock", testRemote, "https://evil.example", nil, nil, map[string]any{"Password": "x"}); rr.Code != 403 {
		t.Fatalf("origem alheia deve ser recusada, veio %d", rr.Code)
	}
	// Funnel (internet pública) nunca
	if rr := ts.req("GET", "/", testRemote, "", map[string]string{"Tailscale-Funnel-Request": "?1"}, nil, nil); rr.Code != 403 {
		t.Fatalf("funnel deve ser recusado, veio %d", rr.Code)
	}
}

func TestRemoteLoginAndSecureCookie(t *testing.T) {
	ts := newTestSrv(t)
	ts.s.RemoteHost, ts.s.RemoteLogin = testRemote, "ana@example.com"
	origin := "https://" + testRemote
	pw := map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"}

	if rr := ts.req("POST", "/api/setup", testRemote, origin, nil, nil, pw); rr.Code != 403 {
		t.Fatalf("sem a conta do Tailscale: %d", rr.Code)
	}
	if rr := ts.req("POST", "/api/setup", testRemote, origin, map[string]string{"Tailscale-User-Login": "outra@example.com"}, nil, pw); rr.Code != 403 {
		t.Fatalf("conta errada: %d", rr.Code)
	}
	// /api/setup não está na lista do perfil restrito: criar cofre só no computador
	if rr := ts.req("POST", "/api/setup", testRemote, origin, map[string]string{"Tailscale-User-Login": "ANA@example.com"}, nil, pw); rr.Code != 403 {
		t.Fatalf("setup remoto deve ser bloqueado: %d", rr.Code)
	}
	// cria o cofre localmente e destrava pelo acesso remoto: o cookie sai com Secure
	if rr, _ := ts.do("/api/setup", "http://127.0.0.1:47821", "", nil, pw); rr.Code != 200 {
		t.Fatalf("setup local: %d", rr.Code)
	}
	ts.s.lock()
	rr := ts.req("POST", "/api/unlock", testRemote, origin, map[string]string{"Tailscale-User-Login": "ana@example.com"}, nil, pw)
	if rr.Code != 200 {
		t.Fatalf("unlock remoto: %d %s", rr.Code, rr.Body)
	}
	c := rr.Header().Get("Set-Cookie")
	if !strings.Contains(c, "ferrolho_session=") || !strings.Contains(c, "Secure") || !strings.Contains(c, "HttpOnly") {
		t.Fatalf("cookie remoto deve ser Secure e HttpOnly: %q", c)
	}
	// o cookie local, por HTTP, não ganha Secure
	ts.s.lock()
	rr2, _ := ts.do("/api/unlock", "http://127.0.0.1:47821", "", nil, pw)
	if c := rr2.Header().Get("Set-Cookie"); strings.Contains(c, "Secure") {
		t.Fatalf("cookie local não deve ser Secure: %q", c)
	}
}
