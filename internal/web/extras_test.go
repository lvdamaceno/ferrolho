package web

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TOTP e anexos de um item: código de 6 dígitos, ida e volta do anexo, e erros.
func TestTOTPAndAttachments(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/var", map[string]any{"Project": "conta", "Env": "prod", "Key": "LOGIN", "Value": "x"})
	ref := "?project=conta&env=prod&key=LOGIN"

	if rr, _ := o.call("GET", "/api/totp"+ref, nil); rr.Code != 404 {
		t.Errorf("TOTP sem semente: %d, esperado 404", rr.Code)
	}
	o.mustOK("POST", "/api/meta", map[string]any{"Project": "conta", "Env": "prod", "Key": "LOGIN", "Meta": map[string]any{"totp": "JBSWY3DPEHPK3PXP"}})
	rr, out := o.call("GET", "/api/totp"+ref, nil)
	code, _ := out["code"].(string)
	if rr.Code != 200 || len(code) != 6 || out["remaining"] == nil {
		t.Fatalf("TOTP: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.call("POST", "/api/meta", map[string]any{"Project": "conta", "Env": "prod", "Key": "LOGIN", "Meta": map[string]any{"totp": "otpauth://hotp/x?secret=ABC"}}); rr.Code != 400 {
		t.Errorf("semente inválida: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/meta", "lixo"); rr.Code != 400 {
		t.Errorf("meta inválido: %d, esperado 400", rr.Code)
	}

	conteudo := []byte("conteúdo \x00 binário")
	att := map[string]any{"Project": "conta", "Env": "prod", "Key": "LOGIN", "Name": "chave.bin", "Data": conteudo}
	o.mustOK("POST", "/api/attachment", att)
	rr, out = o.call("GET", "/api/attachment"+ref+"&name=chave.bin", nil)
	got, _ := base64.StdEncoding.DecodeString(out["data"].(string))
	if rr.Code != 200 || string(got) != string(conteudo) {
		t.Errorf("anexo de volta: %d %q", rr.Code, got)
	}
	if rr, _ := o.call("GET", "/api/attachment"+ref+"&name=outro", nil); rr.Code != 404 {
		t.Errorf("anexo inexistente: %d, esperado 404", rr.Code)
	}
	o.expireReauth()
	if rr, _ := o.call("GET", "/api/attachment"+ref+"&name=chave.bin", nil); rr.Code != 403 {
		t.Errorf("anexo sem reconfirmar: %d, esperado 403", rr.Code)
	}
	if rr, _ := o.call("GET", "/api/totp"+ref, nil); rr.Code != 403 {
		t.Errorf("TOTP sem reconfirmar: %d, esperado 403", rr.Code)
	}
	o.s.mu.Lock()
	o.s.Reauth = 0
	o.s.mu.Unlock()
	o.mustOK("DELETE", "/api/attachment", map[string]any{"Project": "conta", "Env": "prod", "Key": "LOGIN", "Name": "chave.bin"})
	if rr, _ := o.call("GET", "/api/attachment"+ref+"&name=chave.bin", nil); rr.Code != 404 {
		t.Errorf("anexo removido ainda existe: %d", rr.Code)
	}
	if rr, _ := o.call("PUT", "/api/attachment", map[string]any{}); rr.Code != 405 {
		t.Errorf("método inválido: %d, esperado 405", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/attachment", "lixo"); rr.Code != 400 {
		t.Errorf("anexo inválido: %d, esperado 400", rr.Code)
	}
}

// Arquivo-chave e chave de recuperação pela API: ligar, desligar, senha errada, ações inválidas.
func TestSecurityAPI(t *testing.T) {
	o := newOpened(t)
	sec := func(body map[string]any) (*httptest.ResponseRecorder, map[string]any) {
		return o.call("POST", "/api/security", body)
	}

	_, st := o.call("GET", "/api/security", nil)
	if st["keyfile"] != false || st["recovery"] != false {
		t.Fatalf("estado inicial: %v", st)
	}
	if rr, _ := sec(map[string]any{"Action": "nada"}); rr.Code != 400 {
		t.Errorf("ação desconhecida: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("PUT", "/api/security", map[string]any{}); rr.Code != 400 {
		t.Errorf("método inválido: %d, esperado 400", rr.Code)
	}

	// arquivo-chave
	rr, out := sec(map[string]any{"Action": "keyfile-new"})
	kf, err := base64.StdEncoding.DecodeString(out["keyfile"].(string))
	if rr.Code != 200 || err != nil || len(kf) < 16 {
		t.Fatalf("keyfile-new: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := sec(map[string]any{"Action": "keyfile-set", "Password": testPW}); rr.Code != 400 {
		t.Errorf("arquivo-chave vazio: %d, esperado 400", rr.Code)
	}
	if rr, _ := sec(map[string]any{"Action": "keyfile-set", "Password": "senha-errada-errada-1!", "Keyfile": kf}); rr.Code != 401 {
		t.Errorf("senha errada: %d, esperado 401", rr.Code)
	}
	if rr, _ := sec(map[string]any{"Action": "keyfile-set", "Password": testPW, "Keyfile": kf}); rr.Code != 200 {
		t.Fatalf("keyfile-set: %d %s", rr.Code, rr.Body)
	}
	if _, st = o.call("GET", "/api/security", nil); st["keyfile"] != true {
		t.Errorf("arquivo-chave não ficou ligado: %v", st)
	}
	if rr, _ := sec(map[string]any{"Action": "keyfile-off", "Password": testPW}); rr.Code != 401 {
		t.Errorf("desligar sem o arquivo-chave atual: %d, esperado 401", rr.Code)
	}
	if rr, _ := sec(map[string]any{"Action": "keyfile-off", "Password": testPW, "Current": kf}); rr.Code != 200 {
		t.Fatalf("keyfile-off: %d %s", rr.Code, rr.Body)
	}
	o.expireReauth()
	if rr, _ := sec(map[string]any{"Action": "keyfile-set", "Password": testPW, "Keyfile": kf}); rr.Code != 403 {
		t.Errorf("sem reconfirmar: %d, esperado 403", rr.Code)
	}
	if rr, _ := sec(map[string]any{"Action": "recovery-create"}); rr.Code != 403 {
		t.Errorf("recuperação sem reconfirmar: %d, esperado 403", rr.Code)
	}
	o.s.mu.Lock()
	o.s.Reauth = 0
	o.s.mu.Unlock()

	// chave de recuperação, divisão e remoção
	rr, out = sec(map[string]any{"Action": "recovery-create"})
	key, _ := out["key"].(string)
	if rr.Code != 200 || key == "" {
		t.Fatalf("recovery-create: %d %s", rr.Code, rr.Body)
	}
	if _, st = o.call("GET", "/api/security", nil); st["recovery"] != true {
		t.Errorf("recuperação não ficou ligada: %v", st)
	}
	rr, out = sec(map[string]any{"Action": "recovery-split", "Key": key, "N": 3, "K": 2})
	if shares, _ := out["shares"].([]any); rr.Code != 200 || len(shares) != 3 {
		t.Errorf("recovery-split: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := sec(map[string]any{"Action": "recovery-split", "Key": key, "N": 2, "K": 5}); rr.Code != 400 {
		t.Errorf("divisão inválida: %d, esperado 400", rr.Code)
	}
	if rr, _ := sec(map[string]any{"Action": "recovery-remove"}); rr.Code != 200 {
		t.Errorf("recovery-remove: %d", rr.Code)
	}
	if _, st = o.call("GET", "/api/security", nil); st["recovery"] != false {
		t.Errorf("recuperação não foi removida: %v", st)
	}
}

// Segredos do projeto, projetos/ambientes novos e os erros desses handlers.
func TestSecretAndEnvHandlers(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/secret", map[string]any{"Project": "app", "Name": "TOKEN", "Value": "abc"})
	o.mustOK("DELETE", "/api/secret", map[string]any{"Project": "app", "Name": "TOKEN"})
	if rr, _ := o.call("PUT", "/api/secret", map[string]any{"Project": "app"}); rr.Code == 200 {
		t.Errorf("método inválido em /api/secret aceito")
	}
	if rr, _ := o.call("POST", "/api/secret", "lixo"); rr.Code != 400 {
		t.Errorf("JSON inválido: %d, esperado 400", rr.Code)
	}

	o.mustOK("POST", "/api/env", map[string]any{"Project": "novo", "Workspace": "  Time A  "})
	o.mustOK("POST", "/api/env", map[string]any{"Project": "novo", "Env": "prod"})
	if rr, _ := o.call("GET", "/api/tree", nil); !strings.Contains(rr.Body.String(), `"Time A"`) {
		t.Errorf("workspace não aplicado ao projeto novo: %s", rr.Body)
	}
	if rr, _ := o.call("POST", "/api/env", map[string]any{"Project": "x", "Workspace": strings.Repeat("a", 101)}); rr.Code != 400 {
		t.Errorf("workspace longo: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/env", "lixo"); rr.Code != 400 {
		t.Errorf("JSON inválido: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("PUT", "/api/env", map[string]any{"Project": "novo"}); rr.Code == 200 {
		t.Errorf("método inválido em /api/env aceito")
	}
	o.mustOK("DELETE", "/api/env", map[string]any{"Project": "novo", "Env": "prod"})
}

// Verificar versão: compara com a última release e trata falhas do GitHub sem travar.
func TestUpdateCheckAPI(t *testing.T) {
	status, body := 200, `{"tag_name":"v9.0.0","html_url":"x"}`
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/lvdamaceno/ferrolho/releases/latest" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer gh.Close()
	u, _ := url.Parse(gh.URL)
	old := http.DefaultTransport
	http.DefaultTransport = rewriteTo{u, old}
	defer func() { http.DefaultTransport = old }()

	o := newOpened(t)
	o.s.Version = "v0.9.0"
	rr, out := o.call("POST", "/api/update-check", map[string]any{})
	if rr.Code != 200 || out["outdated"] != true || out["known"] != true || out["latest"] != "v9.0.0" {
		t.Fatalf("desatualizado: %d %s", rr.Code, rr.Body)
	}
	o.s.Version = "v9.0.0"
	if _, out = o.call("POST", "/api/update-check", map[string]any{}); out["outdated"] != false {
		t.Errorf("igual à última: %v", out)
	}
	o.s.Version = "dev"
	if _, out = o.call("POST", "/api/update-check", map[string]any{}); out["known"] != false {
		t.Errorf("versão desconhecida: %v", out)
	}
	status, body = 500, `{}`
	if rr, _ := o.call("POST", "/api/update-check", map[string]any{}); rr.Code != 502 {
		t.Errorf("GitHub com erro: %d, esperado 502", rr.Code)
	}
	if rr, _ := o.call("GET", "/api/update-check", nil); rr.Code != 405 {
		t.Errorf("GET: %d, esperado 405", rr.Code)
	}
	gh.Close()
	if rr, _ := o.call("POST", "/api/update-check", map[string]any{}); rr.Code != 502 {
		t.Errorf("sem conexão: %d, esperado 502", rr.Code)
	}
}

// A pasta de downloads é Downloads quando existe, senão a pasta pessoal.
func TestDownloadsDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if got := downloadsDir(); got != home {
		t.Errorf("sem Downloads: %q, esperado %q", got, home)
	}
	if err := os.Mkdir(filepath.Join(home, "Downloads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := downloadsDir(); got != filepath.Join(home, "Downloads") {
		t.Errorf("com Downloads: %q", got)
	}
	if dirExists(filepath.Join(home, "nada")) || !dirExists(home) {
		t.Error("dirExists errado")
	}
}
