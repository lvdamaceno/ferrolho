package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testPW = "Correct-Horse-Battery-Staple-42!"

// opened é um servidor de teste com um cofre criado e aberto (cookie de sessão já guardado).
type opened struct {
	*testSrv
	cookie string
}

func newOpened(t *testing.T) *opened {
	t.Helper()
	ts := newTestSrv(t)
	rr, _ := ts.do("/api/setup", "http://"+goodHost, "", nil, map[string]any{"Password": testPW})
	if rr.Code != 200 {
		t.Fatalf("setup: %d %s", rr.Code, rr.Body)
	}
	o := &opened{testSrv: ts}
	for _, c := range rr.Result().Cookies() {
		if c.Name == "ferrolho_session" {
			o.cookie = c.Name + "=" + c.Value
		}
	}
	if o.cookie == "" {
		t.Fatal("sem cookie de sessão")
	}
	return o
}

func (o *opened) call(method, path string, body any) (*httptest.ResponseRecorder, map[string]any) {
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	rr := o.raw(method, path, goodHost, map[string]string{"X-Ferrolho": "1", "Origin": "http://" + goodHost, "Cookie": o.cookie}, b)
	var out map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	return rr, out
}

func (o *opened) mustOK(method, path string, body any) {
	o.t.Helper()
	if rr, _ := o.call(method, path, body); rr.Code != 200 {
		o.t.Fatalf("%s %s: %d %s", method, path, rr.Code, rr.Body)
	}
}

// Errar a senha trava novas tentativas por um tempo, mesmo que a próxima senha esteja certa.
func TestUnlockBackoff(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/lock", map[string]any{})
	if rr, _ := o.do("/api/unlock", "http://"+goodHost, "", nil, map[string]any{"Password": "errada-errada-errada-1!"}); rr.Code != 401 {
		t.Fatalf("senha errada: %d, esperado 401", rr.Code)
	}
	if rr, _ := o.do("/api/unlock", "http://"+goodHost, "", nil, map[string]any{"Password": testPW}); rr.Code != 429 {
		t.Errorf("logo após errar, mesmo com a senha certa: %d, esperado 429", rr.Code)
	}
}

// Com a reconfirmação ligada, ver valores exige a senha de novo; errar também é limitado.
func TestRevealNeedsReauth(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/var", map[string]any{"Project": "loja", "Env": "prod", "Key": "STRIPE_KEY", "Value": "sk_live_segredo"})
	o.s.mu.Lock()
	o.s.Reauth = time.Minute
	o.s.reauthUntil = time.Now().Add(-time.Second)
	o.s.mu.Unlock()

	q := "?project=loja&env=prod&key=STRIPE_KEY"
	rr, out := o.call("GET", "/api/reveal"+q, nil)
	if rr.Code != 403 || out["code"] != "reauth" {
		t.Fatalf("reveal sem reconfirmar: %d %s", rr.Code, rr.Body)
	}
	if strings.Contains(rr.Body.String(), "sk_live_segredo") {
		t.Fatal("o valor vazou na resposta de bloqueio")
	}
	if rr, _ := o.call("GET", "/api/totp"+q, nil); rr.Code != 403 {
		t.Errorf("totp sem reconfirmar: %d, esperado 403", rr.Code)
	}
	if rr, _ := o.call("GET", "/api/attachment"+q+"&name=x", nil); rr.Code != 403 {
		t.Errorf("anexo sem reconfirmar: %d, esperado 403", rr.Code)
	}

	if rr, _ := o.call("POST", "/api/reauth", map[string]any{"Password": "errada-errada-errada-1!"}); rr.Code != 401 {
		t.Fatalf("reauth com senha errada: %d, esperado 401", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/reauth", map[string]any{"Password": testPW}); rr.Code != 429 {
		t.Errorf("reauth logo após errar: %d, esperado 429", rr.Code)
	}
	o.s.mu.Lock()
	o.s.nextTry = time.Time{}
	o.s.mu.Unlock()
	o.mustOK("POST", "/api/reauth", map[string]any{"Password": testPW})
	rr, out = o.call("GET", "/api/reveal"+q, nil)
	if rr.Code != 200 || out["value"] != "sk_live_segredo" {
		t.Errorf("reveal após reconfirmar: %d %s", rr.Code, rr.Body)
	}
}

// Ciclo de vida: criar, revelar (que fica na auditoria), apagar (vai para a lixeira), restaurar, apagar de vez.
func TestVarLifecycleAndTrash(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/var", map[string]any{"Project": "app", "Env": "dev", "Key": "DB_URL", "Value": "postgres://x"})

	if _, out := o.call("GET", "/api/reveal?project=app&env=dev&key=DB_URL", nil); out["value"] != "postgres://x" {
		t.Fatalf("reveal: %v", out)
	}
	if rr, _ := o.call("GET", "/api/audit", nil); !strings.Contains(rr.Body.String(), "var.reveal") {
		t.Error("revelar um valor deveria constar na auditoria")
	}

	o.mustOK("DELETE", "/api/var", map[string]any{"Project": "app", "Env": "dev", "Key": "DB_URL"})
	if rr, _ := o.call("GET", "/api/reveal?project=app&env=dev&key=DB_URL", nil); rr.Code != 404 {
		t.Errorf("apagado ainda aparece: %d", rr.Code)
	}
	rr, _ := o.call("GET", "/api/trash", nil)
	var rows []map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &rows)
	if len(rows) != 1 {
		t.Fatalf("lixeira: %d itens, esperado 1 (%s)", len(rows), rr.Body)
	}
	id, _ := rows[0]["id"].(string)

	o.mustOK("POST", "/api/trash", map[string]any{"Action": "restore", "ID": id})
	if _, out := o.call("GET", "/api/reveal?project=app&env=dev&key=DB_URL", nil); out["value"] != "postgres://x" {
		t.Errorf("após restaurar: %v", out)
	}

	o.mustOK("DELETE", "/api/var", map[string]any{"Project": "app", "Env": "dev", "Key": "DB_URL"})
	o.mustOK("POST", "/api/trash", map[string]any{"Action": "empty"})
	rr, _ = o.call("GET", "/api/trash", nil)
	if strings.TrimSpace(rr.Body.String()) != "[]" {
		t.Errorf("lixeira após esvaziar: %s", rr.Body)
	}
	if rr, _ := o.call("POST", "/api/trash", map[string]any{"Action": "explodir"}); rr.Code != 400 {
		t.Errorf("ação desconhecida: %d, esperado 400", rr.Code)
	}
}

// Entradas inválidas viram 400/405, nunca 500 nem aceitação silenciosa.
func TestHandlersRejectBadInput(t *testing.T) {
	o := newOpened(t)
	post := func(path, raw string) int {
		r := httptest.NewRequest("POST", path, strings.NewReader(raw))
		r.Host = goodHost
		r.Header.Set("X-Ferrolho", "1")
		r.Header.Set("Origin", "http://"+goodHost)
		r.Header.Set("Cookie", o.cookie)
		rr := httptest.NewRecorder()
		o.h.ServeHTTP(rr, r)
		return rr.Code
	}
	for _, p := range []string{"/api/var", "/api/secret", "/api/env", "/api/meta", "/api/trash", "/api/attachment"} {
		if c := post(p, "{isto não é json"); c != http.StatusBadRequest {
			t.Errorf("%s com JSON quebrado: %d, esperado 400", p, c)
		}
		if c := post(p, `{"CampoQueNaoExiste":1}`); c != http.StatusBadRequest {
			t.Errorf("%s com campo desconhecido: %d, esperado 400", p, c)
		}
	}
	if rr, _ := o.call("PATCH", "/api/var", map[string]any{"Project": "a", "Env": "b", "Key": "c"}); rr.Code != 400 {
		t.Errorf("método PATCH em /api/var: %d, esperado 400", rr.Code)
	}
}

func TestHealthAndBackupsRespond(t *testing.T) {
	o := newOpened(t)
	for _, p := range []string{"/api/health", "/api/backups", "/api/security", "/api/tree", "/api/connectors"} {
		rr, _ := o.call("GET", p, nil)
		if rr.Code != 200 {
			t.Errorf("GET %s: %d %s", p, rr.Code, rr.Body)
		}
	}
}

// Troca segura: o que é enviado para o próprio endereço volta íntegro, e entradas ruins são recusadas.
func TestShareRoundTrip(t *testing.T) {
	o := newOpened(t)
	rr, addr := o.call("GET", "/api/share/address", nil)
	a, _ := addr["address"].(string)
	if rr.Code != 200 || a == "" || addr["fingerprint"] == "" {
		t.Fatalf("share/address: %d %s", rr.Code, rr.Body)
	}
	rr, sent := o.call("POST", "/api/share/send", map[string]any{"To": a, "Name": "SENHA_BANCO", "Value": "valor-super-secreto", "Note": "nota"})
	text, _ := sent["text"].(string)
	if rr.Code != 200 || text == "" {
		t.Fatalf("share/send: %d %s", rr.Code, rr.Body)
	}
	if strings.Contains(text, "valor-super-secreto") {
		t.Fatal("o texto cifrado contém o valor em claro")
	}
	rr, got := o.call("POST", "/api/share/receive", map[string]any{"Text": text, "Project": "recebidos", "Env": "dev", "Name": "SENHA_BANCO"})
	if rr.Code != 200 || got["note"] != "nota" {
		t.Fatalf("share/receive: %d %s", rr.Code, rr.Body)
	}
	name, _ := got["name"].(string)
	if _, out := o.call("GET", "/api/reveal?project=recebidos&env=dev&key="+name, nil); out["value"] != "valor-super-secreto" {
		t.Errorf("valor recebido: %v", out)
	}
	if rr, _ := o.call("GET", "/api/audit", nil); !strings.Contains(rr.Body.String(), "share.send") {
		t.Error("o envio deveria constar na auditoria")
	}

	// adulterar o texto cifrado tem de ser recusado
	bad := text[:len(text)/2] + "AAAA" + text[len(text)/2+4:]
	if rr, _ := o.call("POST", "/api/share/receive", map[string]any{"Text": bad, "Project": "x", "Env": "y", "Name": "z"}); rr.Code != 400 {
		t.Errorf("texto adulterado: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/share/send", map[string]any{"To": "endereço-inválido", "Name": "a", "Value": "b"}); rr.Code != 400 {
		t.Errorf("destino inválido: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/share/receive", map[string]any{"Text": strings.Repeat("A", 3<<20)}); rr.Code != 400 {
		t.Errorf("texto gigante: %d, esperado 400", rr.Code)
	}
}

// Conectores: tudo começa desligado, id desconhecido é recusado e o Render não aceita conta pelo caminho genérico.
func TestConnectorsDefaultsAndValidation(t *testing.T) {
	o := newOpened(t)
	rr, _ := o.call("GET", "/api/connectors", nil)
	var list []struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil || len(list) < 5 {
		t.Fatalf("lista de conectores: %v %s", err, rr.Body)
	}
	hasRender := false
	for _, c := range list {
		if c.Enabled {
			t.Errorf("conector %s vem ligado num cofre novo", c.ID)
		}
		hasRender = hasRender || c.ID == "render"
	}
	if !hasRender {
		t.Error("render deveria estar na lista")
	}
	if rr, _ := o.call("POST", "/api/connectors/enable", map[string]any{"ID": "nao-existe", "Enabled": true}); rr.Code != 400 {
		t.Errorf("conector desconhecido: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/connectors/account", map[string]any{"ID": "render", "Label": "x", "Token": "y"}); rr.Code != 400 {
		t.Errorf("conta do render pelo caminho genérico: %d, esperado 400", rr.Code)
	}
	other := ""
	for _, c := range list {
		if c.ID != "render" {
			other = c.ID
			break
		}
	}
	o.mustOK("POST", "/api/connectors/enable", map[string]any{"ID": other, "Enabled": true})
	rr, _ = o.call("GET", "/api/connectors", nil)
	_ = json.Unmarshal(rr.Body.Bytes(), &list)
	for _, c := range list {
		if c.ID == other && !c.Enabled {
			t.Errorf("%s deveria estar ligado", other)
		}
	}
}

// Backups: criar, listar, verificar com a senha; nomes com caminho e valores absurdos são recusados.
func TestBackups(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/var", map[string]any{"Project": "p", "Env": "e", "Key": "K", "Value": "v"})
	rr, now := o.call("POST", "/api/backups", map[string]any{"Action": "now"})
	file, _ := now["file"].(string)
	if rr.Code != 200 || file == "" {
		t.Fatalf("backup now: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.call("GET", "/api/backups", nil); !strings.Contains(rr.Body.String(), file) {
		t.Errorf("o backup %s deveria estar na lista: %s", file, rr.Body)
	}
	rr, ver := o.call("POST", "/api/backups", map[string]any{"Action": "verify", "Name": file, "Password": testPW})
	if rr.Code != 200 || ver["projects"] != float64(1) {
		t.Errorf("verify: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.call("POST", "/api/backups", map[string]any{"Action": "verify", "Name": file, "Password": "errada-errada-errada-1!"}); rr.Code != 400 {
		t.Errorf("verify com senha errada: %d, esperado 400", rr.Code)
	}
	for _, name := range []string{"../v.db", "/etc/passwd", "..\\..\\x", ""} {
		if rr, _ := o.call("POST", "/api/backups", map[string]any{"Action": "verify", "Name": name, "Password": testPW}); rr.Code != 400 {
			t.Errorf("verify com nome %q: %d, esperado 400", name, rr.Code)
		}
	}
	if rr, _ := o.call("POST", "/api/backups", map[string]any{"Action": "settings", "Keep": 9999}); rr.Code != 400 {
		t.Errorf("keep absurdo: %d, esperado 400", rr.Code)
	}
	o.mustOK("POST", "/api/backups", map[string]any{"Action": "settings", "Keep": 5, "interval_hours": 12})
	if rr, _ := o.call("POST", "/api/backups", map[string]any{"Action": "explodir"}); rr.Code != 400 {
		t.Errorf("ação desconhecida: %d, esperado 400", rr.Code)
	}
}

// Trocar de cofre só aceita nomes simples: nada de sair da pasta do cofre.
func TestSelectVaultRejectsPathNames(t *testing.T) {
	ts := newTestSrv(t)
	before := ts.s.Path
	for _, n := range []string{"../fora", "a/b", "..", "", strings.Repeat("a", 41), "com espaço", `a\b`} {
		rr, _ := ts.do("/api/vaults/select", "http://"+goodHost, "", nil, map[string]any{"Name": n})
		if rr.Code != 400 {
			t.Errorf("nome %q: %d, esperado 400", n, rr.Code)
		}
	}
	if ts.s.Path != before {
		t.Errorf("o caminho do cofre mudou para %s", ts.s.Path)
	}
	if rr, _ := ts.do("/api/vaults/select", "http://"+goodHost, "", nil, map[string]any{"Name": "trabalho"}); rr.Code != 200 {
		t.Errorf("nome válido: %d", rr.Code)
	}
}

// Chave de recuperação: abre o cofre só com uma senha nova e forte, e errar é limitado como na senha.
func TestRecoveryKeyFlow(t *testing.T) {
	o := newOpened(t)
	rr, rec := o.call("POST", "/api/security", map[string]any{"Action": "recovery-create"})
	key, _ := rec["key"].(string)
	if rr.Code != 200 || key == "" {
		t.Fatalf("recovery-create: %d %s", rr.Code, rr.Body)
	}
	o.mustOK("POST", "/api/lock", map[string]any{})
	unlock := func(k, pw string) int {
		rr, _ := o.do("/api/unlock-recovery", "http://"+goodHost, "", nil, map[string]any{"Key": k, "new_password": pw})
		for _, c := range rr.Result().Cookies() { // a recuperação abre uma sessão nova
			if c.Name == "ferrolho_session" {
				o.cookie = c.Name + "=" + c.Value
			}
		}
		return rr.Code
	}
	if c := unlock(key, "123"); c != 400 {
		t.Errorf("senha nova fraca: %d, esperado 400", c)
	}
	if c := unlock("chave-errada", "Nova-Senha-Bem-Forte-77!"); c != 401 {
		t.Fatalf("chave errada: %d, esperado 401", c)
	}
	if c := unlock(key, "Nova-Senha-Bem-Forte-77!"); c != 429 {
		t.Errorf("logo após errar: %d, esperado 429", c)
	}
	o.s.mu.Lock()
	o.s.nextTry = time.Time{}
	o.s.mu.Unlock()
	if c := unlock(key, "Nova-Senha-Bem-Forte-77!"); c != 200 {
		t.Errorf("chave certa e senha nova forte: %d, esperado 200", c)
	}
	o.mustOK("POST", "/api/lock", map[string]any{})
	o.s.mu.Lock()
	o.s.nextTry = time.Time{}
	o.s.mu.Unlock()
	if rr, _ := o.do("/api/unlock", "http://"+goodHost, "", nil, map[string]any{"Password": testPW}); rr.Code != 401 {
		t.Errorf("a senha antiga ainda abre o cofre: %d", rr.Code)
	}
}
