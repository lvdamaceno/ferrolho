package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Toda rota protegida por s.auth. Se alguém registrar uma rota nova sem auth, o teste de cobertura abaixo
// (TestAuthRouteListIsComplete) avisa; se trocar auth por nada, TestProtectedRoutesRejectLockedVault falha.
var protectedRoutes = []string{
	"/api/meta", "/api/totp", "/api/attachment", "/api/trash", "/api/health", "/api/health/breach",
	"/api/import-manager", "/api/backups", "/api/security", "/api/vaults/handover", "/api/workspace",
	"/api/categories", "/api/project/move", "/api/releases", "/api/releases/seen",
	"/api/lan/status", "/api/lan/enable", "/api/lan/disable", "/api/lan/code", "/api/lan/revoke",
	"/api/ext/code", "/api/ext/list", "/api/ext/revoke", "/api/ext/rename", "/api/fido/enable", "/api/fido/disable",
	"/api/hello", "/api/lock", "/api/reauth", "/api/update-check", "/api/update-download",
	"/api/share/address", "/api/share/send", "/api/share/preview", "/api/share/receive",
	"/api/connectors", "/api/connectors/enable", "/api/connectors/account", "/api/connectors/services",
	"/api/connectors/import-all", "/api/connectors/link", "/api/connectors/diff", "/api/connectors/pull", "/api/connectors/push",
	"/api/tree", "/api/reveal", "/api/var", "/api/secret", "/api/env", "/api/import", "/api/export",
	"/api/generate", "/api/audit", "/api/egress", "/api/codes",
	"/api/render/key", "/api/render/services", "/api/render/link", "/api/render/diff",
	"/api/render/import-all", "/api/render/import", "/api/render/pull", "/api/render/push",
}

const goodHost = "127.0.0.1:47821"

func (ts *testSrv) raw(method, path, host string, hdr map[string]string, body []byte) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, bytes.NewReader(body))
	r.Host = host
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	ts.h.ServeHTTP(rr, r)
	return rr
}

// Sem cofre aberto (sem sessão), nenhuma rota protegida pode responder com dados.
func TestProtectedRoutesRejectLockedVault(t *testing.T) {
	ts := newTestSrv(t)
	for _, p := range protectedRoutes {
		rr := ts.raw("POST", p, goodHost, map[string]string{"X-Ferrolho": "1", "Origin": "http://" + goodHost}, []byte("{}"))
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("POST %s sem sessão: %d, esperado 401", p, rr.Code)
		}
	}
}

// Um cookie de sessão errado vale o mesmo que nenhum.
func TestWrongSessionCookieRejected(t *testing.T) {
	ts := newTestSrv(t)
	if rr, _ := ts.do("/api/setup", "http://"+goodHost, "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"}); rr.Code != 200 {
		t.Fatalf("setup: %d %s", rr.Code, rr.Body)
	}
	rr := ts.raw("POST", "/api/tree", goodHost, map[string]string{"X-Ferrolho": "1", "Cookie": "ferrolho_session=" + strings.Repeat("0", 64)}, []byte("{}"))
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("cookie inválido: %d, esperado 401", rr.Code)
	}
}

// Depois de travar, o cookie antigo deixa de valer.
func TestLockInvalidatesSession(t *testing.T) {
	ts := newTestSrv(t)
	rr, _ := ts.do("/api/setup", "http://"+goodHost, "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"})
	if rr.Code != 200 {
		t.Fatalf("setup: %d %s", rr.Code, rr.Body)
	}
	var ck *http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == "ferrolho_session" {
			ck = c
		}
	}
	if ck == nil {
		t.Fatal("sem cookie de sessão")
	}
	if !ck.HttpOnly || ck.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie deve ser HttpOnly e SameSite=Strict: %+v", ck)
	}
	hdr := map[string]string{"X-Ferrolho": "1", "Cookie": ck.Name + "=" + ck.Value}
	if got := ts.raw("POST", "/api/tree", goodHost, hdr, []byte("{}")).Code; got == http.StatusUnauthorized {
		t.Fatalf("com sessão válida a rota deveria responder, veio %d", got)
	}
	if got := ts.raw("POST", "/api/lock", goodHost, hdr, []byte("{}")).Code; got != 200 {
		t.Fatalf("lock: %d", got)
	}
	if got := ts.raw("POST", "/api/tree", goodHost, hdr, []byte("{}")).Code; got != http.StatusUnauthorized {
		t.Errorf("cookie antigo após travar: %d, esperado 401", got)
	}
}

// Defesas do guarda: host (DNS rebinding), origem e cabeçalho CSRF.
func TestGuardRejectsBadRequests(t *testing.T) {
	ts := newTestSrv(t)
	ok := map[string]string{"X-Ferrolho": "1", "Origin": "http://" + goodHost}
	cases := []struct {
		name   string
		method string
		host   string
		hdr    map[string]string
		want   int
	}{
		{"host de outro domínio (DNS rebinding)", "GET", "evil.example.com", nil, 403},
		{"host com porta errada", "GET", "127.0.0.1:9999", nil, 403},
		{"POST sem cabeçalho CSRF", "POST", goodHost, map[string]string{"Origin": "http://" + goodHost}, 403},
		{"POST com origem de outro site", "POST", goodHost, map[string]string{"X-Ferrolho": "1", "Origin": "https://evil.example.com"}, 403},
		{"POST legítimo passa do guarda", "POST", goodHost, ok, 401}, // 401 = chegou na autenticação
	}
	for _, c := range cases {
		if got := ts.raw(c.method, "/api/tree", c.host, c.hdr, []byte("{}")).Code; got != c.want {
			t.Errorf("%s: %d, esperado %d", c.name, got, c.want)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	ts := newTestSrv(t)
	rr := ts.raw("GET", "/api/state", goodHost, nil, nil)
	if rr.Code != 200 {
		t.Fatalf("state: %d", rr.Code)
	}
	for k, want := range map[string]string{"Cache-Control": "no-store", "Referrer-Policy": "no-referrer", "Cross-Origin-Resource-Policy": "same-origin"} {
		if got := rr.Header().Get(k); got != want {
			t.Errorf("%s = %q, esperado %q", k, got, want)
		}
	}
}

// O corpo é limitado a 4 MiB: um POST maior não pode ser aceito.
func TestBodyLimit(t *testing.T) {
	ts := newTestSrv(t)
	big := []byte(`{"Password":"` + strings.Repeat("a", 5<<20) + `"}`)
	rr := ts.raw("POST", "/api/setup", goodHost, map[string]string{"X-Ferrolho": "1", "Origin": "http://" + goodHost}, big)
	if rr.Code == 200 {
		t.Error("corpo de 5 MiB foi aceito")
	}
}

// Garante que a lista acima acompanha o código: toda rota registrada com s.auth(...) precisa estar nela.
func TestAuthRouteListIsComplete(t *testing.T) {
	re := regexp.MustCompile(`HandleFunc\("([^"]+)",\s*s\.auth\(`)
	have := map[string]bool{}
	for _, p := range protectedRoutes {
		have[p] = true
	}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !have[m[1]] {
				t.Errorf("rota %s (em %s) usa s.auth mas não está em protectedRoutes", m[1], f)
			}
		}
	}
}
