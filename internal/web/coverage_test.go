package web

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// vaultOf devolve o cofre aberto do servidor de teste, para preparar dados sem passar pela API.
func (o *opened) vaultOf() *vault.Vault {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	return o.s.v
}

// expireReauth liga a reconfirmação e deixa a última confirmação vencida.
func (o *opened) expireReauth() {
	o.s.mu.Lock()
	o.s.Reauth = time.Minute
	o.s.reauthUntil = time.Now().Add(-time.Second)
	o.s.mu.Unlock()
}

func (o *opened) update(fn func(d *vault.Data) error) {
	o.t.Helper()
	if err := o.vaultOf().Update(fn); err != nil {
		o.t.Fatal(err)
	}
}

// Importar um .env e exportar de volta devolve as mesmas variáveis; erros de projeto/ambiente e método são tratados.
func TestImportExportEnv(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/import", map[string]any{"Project": "api", "Env": "prod", "Text": "A=1\nB=\"dois palavras\"\n# comentário\n"})

	rr, out := o.call("GET", "/api/export?project=api&env=prod", nil)
	if rr.Code != 200 {
		t.Fatalf("export: %d %s", rr.Code, rr.Body)
	}
	text, _ := out["text"].(string)
	if !strings.Contains(text, "A=1") || !strings.Contains(text, "dois palavras") {
		t.Errorf("export sem as variáveis importadas: %q", text)
	}
	if strings.Contains(text, "comentário") {
		t.Errorf("comentário não deveria ir para o export: %q", text)
	}

	if rr, _ := o.call("GET", "/api/export?project=api&env=nao-existe", nil); rr.Code != 404 {
		t.Errorf("export de ambiente inexistente: %d, esperado 404", rr.Code)
	}
	if rr, _ := o.call("GET", "/api/import", nil); rr.Code != 400 {
		t.Errorf("import por GET: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/import", map[string]any{"Project": "api", "Env": "prod", "Text": "linha sem igual"}); rr.Code == 200 {
		t.Errorf("texto que não é .env foi aceito: %s", rr.Body)
	}
}

// Com a reconfirmação ligada, exportar valores também pede a senha de novo.
func TestExportNeedsReauth(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/import", map[string]any{"Project": "api", "Env": "prod", "Text": "A=1\n"})
	o.expireReauth()
	rr, out := o.call("GET", "/api/export?project=api&env=prod", nil)
	if rr.Code != 403 || out["code"] != "reauth" {
		t.Fatalf("export sem reconfirmar: %d %s", rr.Code, rr.Body)
	}
	if strings.Contains(rr.Body.String(), "A=1") {
		t.Error("o valor vazou na resposta de reconfirmação")
	}
}

// O gerador respeita o tamanho e a opção de símbolos.
func TestGenerate(t *testing.T) {
	o := newOpened(t)
	_, out := o.call("GET", "/api/generate?length=40&symbols=0", nil)
	p, _ := out["password"].(string)
	if len(p) != 40 {
		t.Errorf("tamanho %d, esperado 40", len(p))
	}
	if strings.ContainsAny(p, "!@#$%^&*()-_=+[]{};:,.<>?/|~") {
		t.Errorf("senha sem símbolos trouxe símbolo: %q", p)
	}
	_, out = o.call("GET", "/api/generate", nil)
	if p, _ := out["password"].(string); len(p) != 24 {
		t.Errorf("tamanho padrão %d, esperado 24", len(p))
	}
	if rr, _ := o.call("GET", "/api/generate?length=1", nil); rr.Code != 400 {
		t.Errorf("tamanho 1: %d, esperado 400", rr.Code)
	}
}

// A árvore mostra usuário e URL dos logins e um resumo dos outros tipos, mas nunca valores secretos.
func TestTreeShowsHintsNotSecrets(t *testing.T) {
	o := newOpened(t)
	o.update(func(d *vault.Data) error {
		if err := d.SetSecret(pwProject, "Banco", "senha-do-banco-XYZ"); err != nil {
			return err
		}
		if err := d.SetMeta(pwProject, "", "Banco", vault.MetaUpdate{Kind: "login", Fields: []vault.Field{
			{Name: "Usuário", Value: "maria"}, {Name: "URL", Value: "https://banco.exemplo"}, {Name: "PIN", Value: "9999", Secret: true}}}); err != nil {
			return err
		}
		if err := d.SetSecret(pwProject, "Cartão", "4111111111111111"); err != nil {
			return err
		}
		return d.SetMeta(pwProject, "", "Cartão", vault.MetaUpdate{Kind: "card", Fields: []vault.Field{
			{Name: "Titular", Value: "MARIA SILVA"}, {Name: "Validade", Value: "12/30"}, {Name: "CVV", Value: "123", Secret: true}}})
	})
	rr, _ := o.call("GET", "/api/tree", nil)
	body := rr.Body.String()
	for _, want := range []string{"maria", "https://banco.exemplo", "MARIA SILVA · 12/30"} {
		if !strings.Contains(body, want) {
			t.Errorf("a árvore não traz %q", want)
		}
	}
	for _, secret := range []string{"senha-do-banco-XYZ", "9999", "4111111111111111", "123\""} {
		if strings.Contains(body, secret) {
			t.Errorf("a árvore vazou %q", secret)
		}
	}
}

// loginHints e subOf: só campos visíveis; URL enorme é descartada e usuário longo é cortado.
func TestLoginHintsAndSubOf(t *testing.T) {
	s := &vault.Secret{Kind: "login", Fields: []vault.Field{
		{Name: " E-mail ", Value: "a@b.c"}, {Name: "usuário", Value: "ignorado: já há usuário"},
		{Name: "Site", Value: "https://x.y"}, {Name: "login", Value: "oculto", Secret: true},
	}}
	if u, l := loginHints(s); u != "a@b.c" || l != "https://x.y" {
		t.Errorf("hints = %q, %q", u, l)
	}
	long := &vault.Secret{Fields: []vault.Field{{Name: "user", Value: strings.Repeat("u", 300)}, {Name: "url", Value: strings.Repeat("h", 501)}}}
	u, l := loginHints(long)
	if len(u) != 200 || l != "" {
		t.Errorf("limites: usuário %d, url %q", len(u), l)
	}
	for _, kind := range []string{"", "login", "wifi", "note"} {
		if got := subOf(&vault.Secret{Kind: kind, Fields: []vault.Field{{Name: "x", Value: "v"}}}); got != "" {
			t.Errorf("subOf(%q) = %q, esperado vazio", kind, got)
		}
	}
	three := &vault.Secret{Kind: "card", Fields: []vault.Field{{Value: "um"}, {Value: "oculto", Secret: true}, {Value: "dois"}, {Value: "três"}}}
	if got := subOf(three); got != "um · dois" {
		t.Errorf("subOf = %q", got)
	}
}

// Workspaces: mover projeto, renomear, desfazer e apagar; ação inválida e nomes ruins são recusados.
func TestWorkspaceAndMoveProject(t *testing.T) {
	o := newOpened(t)
	for _, p := range []string{"a", "b"} {
		o.mustOK("POST", "/api/import", map[string]any{"Project": p, "Env": "dev", "Text": "K=1\n"})
		o.mustOK("POST", "/api/project/move", map[string]any{"Project": p, "Workspace": "Casa"})
	}
	if rr, _ := o.call("POST", "/api/project/move", map[string]any{"Project": "nao-existe", "Workspace": "X"}); rr.Code == 200 {
		t.Error("mover projeto inexistente foi aceito")
	}
	if rr, out := o.call("POST", "/api/workspace", map[string]any{"Action": "rename", "Name": "Casa", "To": "Escritório"}); rr.Code != 200 || out["projects"] != float64(2) {
		t.Fatalf("rename: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.call("POST", "/api/workspace", map[string]any{"Action": "rename", "Name": "Casa", "To": "Outro"}); rr.Code != 400 {
		t.Errorf("renomear workspace que não existe mais: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/workspace", map[string]any{"Action": "explodir", "Name": "Escritório"}); rr.Code != 400 {
		t.Errorf("ação inválida: %d, esperado 400", rr.Code)
	}
	if rr, out := o.call("POST", "/api/workspace", map[string]any{"Action": "ungroup", "Name": "Escritório"}); rr.Code != 200 || out["projects"] != float64(2) {
		t.Fatalf("ungroup: %d %s", rr.Code, rr.Body)
	}
	// os projetos continuam existindo depois de desagrupar
	if rr, _ := o.call("GET", "/api/export?project=a&env=dev", nil); rr.Code != 200 {
		t.Errorf("projeto sumiu ao desagrupar: %d", rr.Code)
	}
	o.mustOK("POST", "/api/project/move", map[string]any{"Project": "a", "Workspace": "Casa"})
	if rr, out := o.call("POST", "/api/workspace", map[string]any{"Action": "delete", "Name": "Casa"}); rr.Code != 200 || out["projects"] != float64(1) {
		t.Fatalf("delete: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.call("POST", "/api/workspace", "isto não é um objeto"); rr.Code != 400 {
		t.Errorf("corpo inválido: %d, esperado 400", rr.Code)
	}
}

// Categorias: listar, substituir, renomear junto com os itens e recusar repetidas.
func TestCategoriesAPI(t *testing.T) {
	o := newOpened(t)
	if rr, out := o.call("GET", "/api/categories", nil); rr.Code != 200 || out["list"] == nil {
		t.Fatalf("listar: %d %s", rr.Code, rr.Body)
	}
	rr, out := o.call("POST", "/api/categories", map[string]any{"List": []map[string]any{{"Name": "Trabalho", "Icon": "briefcase"}, {"Name": "Banco"}}})
	if rr.Code != 200 {
		t.Fatalf("salvar: %d %s", rr.Code, rr.Body)
	}
	if l, _ := out["list"].([]any); len(l) != 2 {
		t.Errorf("lista salva com %d categorias, esperado 2", len(l))
	}
	if rr, _ := o.call("POST", "/api/categories", map[string]any{"List": []map[string]any{{"Name": "Banco"}, {"Name": "banco"}}}); rr.Code != 400 {
		t.Errorf("categoria repetida: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/categories", map[string]any{"List": []map[string]any{{"Name": "  "}}}); rr.Code != 400 {
		t.Errorf("categoria sem nome: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/categories", map[string]any{"List": []map[string]any{{"Name": "X", "Color": "vermelho"}}}); rr.Code != 400 {
		t.Errorf("cor inválida: %d, esperado 400", rr.Code)
	}
	// a lista anterior continua depois das recusas
	if _, out := o.call("GET", "/api/categories", nil); len(out["list"].([]any)) != 2 {
		t.Error("uma gravação recusada alterou a lista")
	}
}

// Extensões pareadas: a interface lista e revoga; revogar um id desconhecido dá erro.
func TestExtensionListAndRevoke(t *testing.T) {
	o := newOpened(t)
	o.update(func(d *vault.Data) error {
		d.Settings.Extensions = []vault.ExtPair{{ID: "id-1", Name: "Chrome", Origin: "chrome-extension://abc"}, {ID: "id-2", Name: "Firefox", Origin: "moz-extension://def"}}
		return nil
	})
	rr, _ := o.call("GET", "/api/ext/list", nil)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "Chrome") || !strings.Contains(rr.Body.String(), "Firefox") {
		t.Fatalf("list: %d %s", rr.Code, rr.Body)
	}
	if strings.Contains(rr.Body.String(), "Token") || strings.Contains(strings.ToLower(rr.Body.String()), "\"token") {
		t.Errorf("a lista expõe token: %s", rr.Body)
	}
	o.mustOK("POST", "/api/ext/revoke", map[string]any{"ID": "id-1"})
	rr, _ = o.call("GET", "/api/ext/list", nil)
	if strings.Contains(rr.Body.String(), "Chrome") || !strings.Contains(rr.Body.String(), "Firefox") {
		t.Errorf("depois de revogar: %s", rr.Body)
	}
	if rr, _ := o.call("POST", "/api/ext/revoke", map[string]any{"ID": "id-1"}); rr.Code == 200 {
		t.Error("revogar duas vezes devolveu sucesso")
	}
	if rr, _ := o.call("GET", "/api/ext/revoke", nil); rr.Code != 400 {
		t.Errorf("revogar por GET: %d, esperado 400", rr.Code)
	}
}

// Partes da chave de recuperação: juntar devolve a chave; partes ruins ou insuficientes são recusadas.
func TestRecoveryCombineAPI(t *testing.T) {
	o := newOpened(t)
	key, err := o.vaultOf().CreateRecovery()
	if err != nil {
		t.Fatal(err)
	}
	shares, err := vault.SplitRecovery(key, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	rr, out := o.do("/api/recovery/combine", "http://"+goodHost, "", nil, map[string]any{"Shares": shares[:2]})
	if rr.Code != 200 || out["key"] != key {
		t.Fatalf("combine: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.do("/api/recovery/combine", "http://"+goodHost, "", nil, map[string]any{"Shares": shares[:1]}); rr.Code != 400 {
		t.Errorf("uma parte só: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.do("/api/recovery/combine", "http://"+goodHost, "", nil, map[string]any{"Shares": []string{"FRP1-2-AAAA", "lixo"}}); rr.Code != 400 {
		t.Errorf("partes inválidas: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.do("/api/recovery/combine", "http://"+goodHost, "", nil, "não é objeto"); rr.Code != 400 {
		t.Errorf("corpo inválido: %d, esperado 400", rr.Code)
	}
}

// A cópia de entrega abre só com a senha nova, traz só o projeto pedido e não mexe no cofre aberto.
func TestHandoverAPI(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/import", map[string]any{"Project": "publico", "Env": "dev", "Text": "A=1\n"})
	o.mustOK("POST", "/api/import", map[string]any{"Project": "privado", "Env": "dev", "Text": "B=2\n"})

	const novaSenha = "Outra-Senha-Bem-Longa-77!"
	rr, out := o.call("POST", "/api/vaults/handover", map[string]any{"Password": novaSenha, "Project": "publico"})
	if rr.Code != 200 {
		t.Fatalf("handover: %d %s", rr.Code, rr.Body)
	}
	if name, _ := out["name"].(string); !strings.HasSuffix(name, "-entrega.db") {
		t.Errorf("nome do arquivo: %q", name)
	}
	raw, err := base64.StdEncoding.DecodeString(out["data"].(string))
	if err != nil || len(raw) == 0 {
		t.Fatalf("dados inválidos: %v", err)
	}
	if strings.Contains(string(raw), "publico") || strings.Contains(string(raw), "A=1") {
		t.Error("o arquivo de entrega tem texto aberto")
	}
	p := filepath.Join(t.TempDir(), "entrega.db")
	if err := os.WriteFile(p, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := vault.Open(p, testPW); err == nil {
		t.Error("a cópia abriu com a senha do cofre original")
	}
	cp, err := vault.Open(p, novaSenha)
	if err != nil {
		t.Fatalf("abrir com a senha nova: %v", err)
	}
	_ = cp.View(func(d *vault.Data) error {
		if _, ok := d.Projects["publico"]; !ok {
			t.Error("o projeto pedido não veio")
		}
		if _, ok := d.Projects["privado"]; ok {
			t.Error("um projeto não pedido veio junto")
		}
		return nil
	})
	// o cofre aberto continua intacto
	if rr, _ := o.call("GET", "/api/export?project=privado&env=dev", nil); rr.Code != 200 {
		t.Errorf("o cofre original mudou: %d", rr.Code)
	}

	if rr, _ := o.call("POST", "/api/vaults/handover", map[string]any{"Password": "curta"}); rr.Code != 400 {
		t.Errorf("senha fraca: %d, esperado 400", rr.Code)
	}
	o.expireReauth()
	if rr, _ := o.call("POST", "/api/vaults/handover", map[string]any{"Password": novaSenha}); rr.Code != 403 {
		t.Errorf("sem reconfirmar: %d, esperado 403", rr.Code)
	}
}

// A checagem de vazamento só roda por POST explícito (nada de consulta externa por GET).
func TestHealthBreachRequiresPost(t *testing.T) {
	o := newOpened(t)
	if rr, _ := o.call("GET", "/api/health/breach", nil); rr.Code != 405 {
		t.Errorf("GET: %d, esperado 405", rr.Code)
	}
	// sem logins no cofre, o POST não consulta nada e responde 0 verificados
	rr, out := o.call("POST", "/api/health/breach", map[string]any{})
	if rr.Code != 200 || out["checked"] != float64(0) {
		t.Errorf("POST sem logins: %d %s", rr.Code, rr.Body)
	}
}

// Utilitários da rede local: IPs só privados e nome .local em minúsculas.
func TestLANHelpers(t *testing.T) {
	for _, ip := range privateIPv4s() {
		if !ip.IsPrivate() || ip.To4() == nil {
			t.Errorf("IP não privado ou não IPv4: %v", ip)
		}
	}
	if h := lanHostName(); !strings.HasSuffix(h, ".local") || h != strings.ToLower(h) || strings.Contains(strings.TrimSuffix(h, ".local"), ".") {
		t.Errorf("nome de host inesperado: %q", h)
	}
	if got, want := LANDir("/a/b/cofre.db"), filepath.Join("/a/b", "lan"); got != want {
		t.Errorf("LANDir = %q, esperado %q", got, want)
	}
}
