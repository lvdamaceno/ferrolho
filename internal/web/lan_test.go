package web

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLANCert(t *testing.T) {
	dir := t.TempDir()
	ips := []net.IP{net.ParseIP("192.168.1.20").To4()}
	c, der, err := loadOrCreateLANCert(dir, []string{"meu-mac.local"}, ips, true)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(der)
	if leaf.VerifyHostname("meu-mac.local") != nil || leaf.VerifyHostname("192.168.1.20") != nil || leaf.VerifyHostname("evil.example") == nil {
		t.Fatal("o certificado deve cobrir só o nome e o IP informados")
	}
	if len(leaf.PermittedDNSDomains) != 1 || len(leaf.PermittedIPRanges) != 1 || leaf.PermittedIPRanges[0].String() != "192.168.1.0/24" || !leaf.PermittedDNSDomainsCritical {
		t.Fatalf("restrições de nome ausentes: %+v", leaf)
	}
	if st, err := os.Stat(filepath.Join(dir, "key.pem")); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("a chave deve ter permissão 0600: %v %v", st, err)
	}
	// segunda chamada reaproveita
	c2, _, err := loadOrCreateLANCert(dir, []string{"meu-mac.local"}, ips, true)
	if err != nil || !bytes.Equal(c.Certificate[0], c2.Certificate[0]) {
		t.Fatal("deveria reaproveitar o certificado salvo")
	}
	// IP novo (outra rede) regenera: o certificado precisa cobrir o endereço mostrado
	c4, _, _ := loadOrCreateLANCert(dir, []string{"meu-mac.local"}, []net.IP{net.IPv4(192, 168, 50, 158)}, true)
	if bytes.Equal(c.Certificate[0], c4.Certificate[0]) {
		t.Fatal("IP novo deveria gerar um certificado novo")
	}
	// com aparelhos pareados o certificado é mantido, para ninguém ter que confiar de novo
	c5, _, _ := loadOrCreateLANCert(dir, []string{"meu-mac.local"}, []net.IP{net.IPv4(10, 9, 8, 7)}, false)
	if !bytes.Equal(c4.Certificate[0], c5.Certificate[0]) {
		t.Fatal("com aparelhos pareados o certificado não deve mudar por causa do IP")
	}
	if !sameIPs([]net.IP{net.IPv4(10, 0, 0, 1), net.IPv4(10, 0, 0, 2)}, []net.IP{net.IPv4(10, 0, 0, 2), net.IPv4(10, 0, 0, 1)}) || sameIPs([]net.IP{net.IPv4(10, 0, 0, 1)}, []net.IP{net.IPv4(10, 0, 0, 3)}) {
		t.Fatal("sameIPs")
	}
	// nome novo regenera
	c3, _, _ := loadOrCreateLANCert(dir, []string{"outro.local"}, ips, true)
	if bytes.Equal(c.Certificate[0], c3.Certificate[0]) {
		t.Fatal("nome diferente deveria gerar outro certificado")
	}
	if !strings.Contains(fingerprint(der), ":") || len(fingerprint(der)) != 95 {
		t.Fatalf("impressão digital: %q", fingerprint(der))
	}
}

const lanHost = "meu-mac.local:47822"

func lanSrv(t *testing.T) (*testSrv, string) {
	t.Helper()
	ts := newTestSrv(t)
	dir := t.TempDir()
	cert, der, err := loadOrCreateLANCert(dir, []string{"meu-mac.local"}, []net.IP{net.ParseIP("192.168.1.20").To4()}, true)
	if err != nil {
		t.Fatal(err)
	}
	ts.s.lan.Store(&lanState{dir: dir, port: 47822, cert: cert, der: der, fp: fingerprint(der),
		hosts: map[string]bool{lanHost: true, "192.168.1.20:47822": true}, ips: []net.IP{net.ParseIP("192.168.1.20").To4()}})
	return ts, dir
}

// lanReq simula uma requisição que chegou pelo listener da rede local.
func (ts *testSrv) lanReq(method, path, host string, cookie *http.Cookie, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	r = r.WithContext(context.WithValue(r.Context(), lanCtxKey{}, true))
	r.Host = host
	r.Header.Set("X-Ferrolho", "1")
	if method == "POST" {
		r.Header.Set("Origin", "https://"+host)
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	rr := httptest.NewRecorder()
	ts.h.ServeHTTP(rr, r)
	return rr
}

func pairDevice(t *testing.T, ts *testSrv) *http.Cookie {
	t.Helper()
	code := ts.s.NewLANCode()
	rr := ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": code, "Name": "iPhone"})
	if rr.Code != 200 {
		t.Fatalf("pareamento: %d %s", rr.Code, rr.Body)
	}
	for _, c := range rr.Result().Cookies() {
		if c.Name == lanCookie {
			if !strings.Contains(rr.Header().Get("Set-Cookie"), "Secure") || !c.HttpOnly {
				t.Fatalf("cookie do aparelho deve ser Secure e HttpOnly: %q", rr.Header().Get("Set-Cookie"))
			}
			return c
		}
	}
	t.Fatal("sem cookie do aparelho")
	return nil
}

func TestLANGateBeforePairing(t *testing.T) {
	ts, _ := lanSrv(t)
	// Host errado, mesmo pelo listener da LAN
	for _, h := range []string{"127.0.0.1:47821", "evil.example", "meu-mac.local", "meu-mac.local:1"} {
		if rr := ts.lanReq("GET", "/lan.html", h, nil, nil); rr.Code != 403 {
			t.Fatalf("Host %q deveria ser recusado, veio %d", h, rr.Code)
		}
	}
	// raiz manda para o pareamento; a página, o script e o certificado abrem
	if rr := ts.lanReq("GET", "/", lanHost, nil, nil); rr.Code != 302 || rr.Header().Get("Location") != "/lan.html" {
		t.Fatalf("raiz: %d %v", rr.Code, rr.Header())
	}
	for _, p := range []string{"/lan.html", "/lan.js", "/lan.css", "/icon.png", "/favicon.svg", "/lan/cert.crt", "/lan/ferrolho.mobileconfig", "/lan/info"} {
		if rr := ts.lanReq("GET", p, lanHost, nil, nil); rr.Code != 200 {
			t.Fatalf("GET %s: %d", p, rr.Code)
		}
	}
	// ícones e manifesto abrem sem parear (o iOS os busca sem cookie) e, na rede local, levam o selo de telefone
	for _, p := range []string{"/apple-touch-icon.png", "/icon-512.png", "/manifest.webmanifest", "/favicon.ico"} {
		if rr := ts.lanReq("GET", p, lanHost, nil, nil); rr.Code != 200 {
			t.Fatalf("GET %s sem parear: %d", p, rr.Code)
		}
	}
	phone, _ := staticFS.ReadFile("static/phone/icon-512.png")
	desktop, _ := staticFS.ReadFile("static/icon-512.png")
	if rr := ts.lanReq("GET", "/icon-512.png", lanHost, nil, nil); len(phone) == 0 || bytes.Equal(phone, desktop) || !bytes.Equal(rr.Body.Bytes(), phone) {
		t.Fatal("pela rede local o ícone deve ser o do celular")
	}
	// pela rede local a página já leva o ícone de telefone embutido (o iOS busca o arquivo por fora do Safari)
	for _, p := range []string{"/lan.html"} {
		rr := ts.lanReq("GET", p, lanHost, nil, nil)
		if !strings.Contains(rr.Body.String(), `rel="apple-touch-icon" sizes="180x180" href="data:image/png;base64,`) {
			t.Fatalf("%s sem o ícone embutido: %s", p, rr.Body.String()[:300])
		}
	}
	// perfil do iPhone: tipo certo, certificado embutido e sem a chave privada
	rr := ts.lanReq("GET", "/lan/ferrolho.mobileconfig", lanHost, nil, nil)
	pb := rr.Body.String()
	if !strings.HasPrefix(rr.Header().Get("Content-Type"), "application/x-apple-aspen-config") || !strings.Contains(pb, "com.apple.security.root") ||
		!strings.Contains(pb, base64.StdEncoding.EncodeToString(ts.s.lan.Load().der)) || strings.Contains(pb, "PRIVATE") {
		t.Fatalf("perfil: %s", pb)
	}
	if rr := ts.lanReq("GET", "/lan/info", lanHost, nil, nil); !strings.Contains(rr.Body.String(), ts.s.lan.Load().fp) {
		t.Fatalf("info: %s", rr.Body.String())
	}
	// o que não é da página de pareamento continua fechado
	for _, p := range []string{"/app.js", "/style.css", "/api/state"} {
		if rr := ts.lanReq("GET", p, lanHost, nil, nil); rr.Code != 403 {
			t.Fatalf("GET %s sem parear deveria ser 403: %d", p, rr.Code)
		}
	}
	if rr := ts.lanReq("GET", "/lan/cert.crt", lanHost, nil, nil); !bytes.Equal(rr.Body.Bytes(), ts.s.lan.Load().der) {
		t.Fatal("o certificado servido deve ser o do servidor")
	}
	// qualquer outra coisa, sem pareamento
	for _, c := range [][2]string{{"GET", "/api/state"}, {"GET", "/app.js"}, {"POST", "/api/unlock"}, {"POST", "/api/setup"}, {"GET", "/ext/status"}, {"POST", "/api/export"}} {
		if rr := ts.lanReq(c[0], c[1], lanHost, nil, map[string]any{"Password": "x"}); rr.Code != 403 {
			t.Fatalf("%s %s sem parear deveria ser 403, veio %d", c[0], c[1], rr.Code)
		}
	}
	// o listener local não aceita o nome da LAN
	if rr := ts.req("GET", "/", lanHost, "", nil, nil, nil); rr.Code != 403 {
		t.Fatalf("o nome da rede local no listener de loopback deve ser recusado, veio %d", rr.Code)
	}
}

func TestLANPairingCode(t *testing.T) {
	ts, _ := lanSrv(t)
	// sem código gerado
	if rr := ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": "00000000"}); rr.Code != 403 {
		t.Fatalf("sem código: %d", rr.Code)
	}
	code := ts.s.NewLANCode()
	if rr := ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": "99999999"}); rr.Code != 403 {
		t.Fatalf("código errado: %d", rr.Code)
	}
	if rr := ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": code, "Name": "x"}); rr.Code != 200 {
		t.Fatalf("código certo: %d", rr.Code)
	}
	// uso único
	if rr := ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": code}); rr.Code != 403 {
		t.Fatalf("reuso do código: %d", rr.Code)
	}
	// palpites demais da mesma origem esgotam as tentativas dela, inclusive com o código certo
	code = ts.s.NewLANCode()
	for i := 0; i < lanMaxTries; i++ {
		ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": "11111111"})
	}
	if rr := ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": code}); rr.Code != 403 {
		t.Fatalf("depois de %d erros o código deve morrer: %d", lanMaxTries, rr.Code)
	}
	// o endpoint não existe no listener de loopback
	ts.s.NewLANCode()
	if rr, _ := ts.do("/api/lan/pair", "http://127.0.0.1:47821", "", nil, map[string]any{"Code": "1"}); rr.Code != 404 {
		t.Fatalf("pareamento pelo loopback deve dar 404, veio %d", rr.Code)
	}
}

func TestLANPairedProfileAndRevoke(t *testing.T) {
	ts, dir := lanSrv(t)
	ck := pairDevice(t, ts)

	// pareado: a interface e a API do dia a dia abrem
	for _, p := range []string{"/", "/app.js", "/manifest.webmanifest", "/api/state"} {
		if rr := ts.lanReq("GET", p, lanHost, ck, nil); rr.Code != 200 {
			t.Fatalf("pareado GET %s: %d", p, rr.Code)
		}
	}
	// mas o perfil continua restrito
	for _, p := range []string{"/api/export", "/api/backups", "/api/security", "/api/vaults/handover", "/ext/status", "/api/unlock-touchid", "/api/setup", "/api/connectors"} {
		if rr := ts.lanReq("POST", p, lanHost, ck, map[string]any{}); rr.Code != 403 {
			t.Fatalf("pareado %s deveria ser bloqueado, veio %d", p, rr.Code)
		}
	}
	// o celular não vê Touch ID, Windows Hello nem chave de segurança na tela de desbloqueio
	if rr := ts.lanReq("GET", "/api/state", lanHost, ck, nil); strings.Contains(rr.Body.String(), `"touchid":true`) || !strings.Contains(rr.Body.String(), `"touchid":false`) || !strings.Contains(rr.Body.String(), `"fido":false`) {
		t.Fatalf("state no celular: %s", rr.Body.String())
	}
	if rr := ts.lanReq("GET", "/", lanHost, ck, nil); !strings.Contains(rr.Body.String(), `href="data:image/png;base64,`) || strings.Contains(rr.Body.String(), "apple-touch-icon.png?v=2") {
		t.Fatal("o app no celular deve levar o ícone embutido")
	}
	// aparelho já pareado que abre a página de pareamento (QR, favorito) vai para o app, sem erro em JSON
	if rr := ts.lanReq("GET", "/lan.html", lanHost, ck, nil); rr.Code != 302 || rr.Header().Get("Location") != "/" {
		t.Fatalf("pareado em /lan.html deve ir para o app: %d %v", rr.Code, rr.Header())
	}
	// cookie inventado não vale
	if rr := ts.lanReq("GET", "/api/state", lanHost, &http.Cookie{Name: lanCookie, Value: strings.Repeat("a", 64)}, nil); rr.Code != 403 {
		t.Fatalf("cookie falso: %d", rr.Code)
	}
	// a senha mestra continua exigida: sem cofre criado, o desbloqueio falha
	if rr := ts.lanReq("POST", "/api/unlock", lanHost, ck, map[string]any{"Password": "qualquer-senha-longa"}); rr.Code == 200 {
		t.Fatal("o desbloqueio não pode passar sem a senha certa")
	}
	// o arquivo só guarda o hash do token
	b, _ := os.ReadFile(filepath.Join(dir, "devices.json"))
	if strings.Contains(string(b), ck.Value) {
		t.Fatal("o token não pode estar em texto puro no arquivo")
	}
	if st, _ := os.Stat(filepath.Join(dir, "devices.json")); st.Mode().Perm() != 0o600 {
		t.Fatalf("devices.json deve ser 0600: %v", st.Mode())
	}
	devs := LANDevices(dir)
	if len(devs) != 1 || devs[0].Name != "iPhone" || devs[0].Hash != "" {
		t.Fatalf("lista: %+v", devs)
	}
	// revogar vale na hora, sem reiniciar
	if err := LANRevoke(dir, devs[0].ID); err != nil {
		t.Fatal(err)
	}
	if rr := ts.lanReq("GET", "/api/state", lanHost, ck, nil); rr.Code != 403 {
		t.Fatalf("depois de revogar: %d", rr.Code)
	}
	if err := LANRevoke(dir, "nao-existe"); err == nil {
		t.Fatal("revogar ID inexistente deveria falhar")
	}
}

func TestLANOffByDefault(t *testing.T) {
	ts := newTestSrv(t) // sem lan
	// mesmo marcada como LAN, sem o modo ligado nada passa
	if rr := ts.lanReq("GET", "/lan.html", lanHost, nil, nil); rr.Code != 403 {
		t.Fatalf("sem modo LAN: %d", rr.Code)
	}
}

func TestLANAppAPI(t *testing.T) {
	ts, _ := lanSrv(t)
	const local = "http://127.0.0.1:47821"
	rr, _ := ts.do("/api/setup", local, "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"})
	var session *http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == "ferrolho_session" {
			session = c
		}
	}
	if session == nil {
		t.Fatal("sem sessão")
	}
	// status e código, pelo app local
	_, st := ts.do("/api/lan/status", local, "", session, map[string]any{})
	if st["enabled"] != true || !strings.HasSuffix(fmtS(st["url_name"]), ".local:47822/lan.html") {
		t.Fatalf("status: %v", st)
	}
	_, cd := ts.do("/api/lan/code", local, "", session, map[string]any{})
	code := fmtS(cd["code"])
	if len(code) != 8 || !strings.HasSuffix(fmtS(cd["url_name"]), "/lan.html#"+code) || !strings.HasSuffix(fmtS(cd["url_ip"]), "/lan.html#"+code) {
		t.Fatalf("código: %v", cd)
	}
	// o código do QR pareia um aparelho
	rp := ts.lanReq("POST", "/api/lan/pair", lanHost, nil, map[string]any{"Code": code, "Name": "Celular do QR"})
	if rp.Code != 200 {
		t.Fatalf("pareamento com o código do QR: %d", rp.Code)
	}
	var dev *http.Cookie
	for _, c := range rp.Result().Cookies() {
		if c.Name == lanCookie {
			dev = c
		}
	}
	// um aparelho pareado NÃO alcança as rotas do app (ligar, desligar, código, remover)
	for _, p := range []string{"/api/lan/status", "/api/lan/enable", "/api/lan/disable", "/api/lan/code", "/api/lan/revoke"} {
		if rr := ts.lanReq("POST", p, lanHost, dev, map[string]any{"ID": "x"}); rr.Code != 403 {
			t.Fatalf("o celular não pode chamar %s, veio %d", p, rr.Code)
		}
	}
	// lista e remoção pelo app
	_, st = ts.do("/api/lan/status", local, "", session, map[string]any{})
	devs, _ := st["devices"].([]any)
	if len(devs) != 1 || strings.Contains(fmtS(st), "hash") {
		t.Fatalf("aparelhos: %v", st)
	}
	id := devs[0].(map[string]any)["id"].(string)
	if rr, _ := ts.do("/api/lan/revoke", local, "", session, map[string]any{"ID": id}); rr.Code != 200 {
		t.Fatalf("revogar: %d", rr.Code)
	}
	if rr := ts.lanReq("GET", "/api/state", lanHost, dev, nil); rr.Code != 403 {
		t.Fatalf("aparelho removido: %d", rr.Code)
	}
	// sem sessão no app, nada
	if rr, _ := ts.do("/api/lan/code", local, "", nil, map[string]any{}); rr.Code == 200 {
		t.Fatal("sem sessão não pode gerar código")
	}
	// desligar fecha tudo
	if rr, _ := ts.do("/api/lan/disable", local, "", session, map[string]any{}); rr.Code != 200 {
		t.Fatalf("desligar: %d", rr.Code)
	}
	if rr := ts.lanReq("GET", "/lan.html", lanHost, nil, nil); rr.Code != 403 {
		t.Fatalf("desligado: %d", rr.Code)
	}
	if _, st = ts.do("/api/lan/status", local, "", session, map[string]any{}); st["enabled"] != false {
		t.Fatalf("status desligado: %v", st)
	}
}

func fmtS(v any) string { b, _ := json.Marshal(v); return strings.Trim(string(b), `"`) }
