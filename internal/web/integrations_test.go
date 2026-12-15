package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// hostingFake finge, no mesmo servidor, o Render e a Vercel. As requisições saem pelo
// http.DefaultTransport, então basta redirecioná-lo para cá (como nos testes de internal/render).
type hostingFake struct {
	mu         sync.Mutex
	renderEV   map[string]string // variáveis do serviço srv-1
	renderPut  map[string]string
	vercelEV   []map[string]any
	vercelPost []string
	fail       bool // todas as chamadas devolvem 500
}

type rewriteTo struct {
	to   *url.URL
	next http.RoundTripper
}

func (rw rewriteTo) RoundTrip(r *http.Request) (*http.Response, error) {
	r2 := r.Clone(r.Context())
	r2.URL.Scheme, r2.URL.Host = rw.to.Scheme, rw.to.Host
	return rw.next.RoundTrip(r2)
}

func useHostingFake(t *testing.T, f *hostingFake) {
	t.Helper()
	srv := httptest.NewServer(f)
	u, _ := url.Parse(srv.URL)
	old := http.DefaultTransport
	http.DefaultTransport = rewriteTo{u, old}
	t.Cleanup(func() { http.DefaultTransport = old; srv.Close() })
}

func (f *hostingFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		http.Error(w, `{"message":"quebrou"}`, 500)
		return
	}
	p := r.URL.Path
	enc := json.NewEncoder(w)
	switch {
	// ---- Render ----
	case p == "/v1/owners":
		_ = enc.Encode([]map[string]any{{"owner": map[string]string{"id": "own-1", "name": "Acme"}}})
	case p == "/v1/projects":
		_ = enc.Encode([]map[string]any{{"cursor": "c", "project": map[string]string{"id": "prj-1", "name": "Site"}}})
	case p == "/v1/environments":
		_ = enc.Encode([]map[string]any{{"cursor": "c", "environment": map[string]string{"id": "evm-1", "name": "production", "projectId": "prj-1"}}})
	case p == "/v1/services":
		_ = enc.Encode([]map[string]any{{"cursor": "c1", "service": map[string]string{"id": "srv-1", "name": "api", "type": "web_service", "ownerId": "own-1", "environmentId": "evm-1"}}})
	case p == "/v1/services/srv-1/env-vars" && r.Method == "PUT":
		var in []map[string]string
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &in)
		f.renderPut = map[string]string{}
		for _, e := range in {
			f.renderPut[e["key"]] = e["value"]
		}
		_, _ = w.Write([]byte("[]"))
	case p == "/v1/services/srv-1/env-vars":
		var out []map[string]any
		i := 0
		for k, v := range f.renderEV {
			i++
			out = append(out, map[string]any{"cursor": fmt.Sprintf("c%d", i), "envVar": map[string]string{"key": k, "value": v}})
		}
		_ = enc.Encode(out)
	// ---- Vercel ----
	case p == "/v2/teams":
		_, _ = w.Write([]byte(`{"teams":[]}`))
	case p == "/v9/projects":
		_, _ = w.Write([]byte(`{"projects":[{"id":"p1","name":"loja"}],"pagination":{}}`))
	case p == "/v9/projects/p1/env":
		_ = enc.Encode(map[string]any{"envs": f.vercelEV})
	case p == "/v10/projects/p1/env" && r.Method == "POST":
		b, _ := io.ReadAll(r.Body)
		f.vercelPost = append(f.vercelPost, string(b))
		_, _ = w.Write([]byte("{}"))
	default:
		http.NotFound(w, r)
	}
}

func varValue(o *opened, project, env, key string) string {
	_, out := o.call("GET", "/api/reveal?project="+project+"&env="+env+"&key="+key, nil)
	s, _ := out["value"].(string)
	return s
}

func TestRenderAPI(t *testing.T) {
	f := &hostingFake{renderEV: map[string]string{"A": "1", "B": "2"}}
	useHostingFake(t, f)
	o := newOpened(t)

	// sem key configurada
	if rr, _ := o.call("GET", "/api/render/services", nil); rr.Code != 400 {
		t.Errorf("serviços sem key: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("PUT", "/api/render/key", map[string]any{"Label": "x", "Key": "k"}); rr.Code != 405 {
		t.Errorf("método inválido: %d, esperado 405", rr.Code)
	}
	if rr := o.raw("POST", "/api/render/key", goodHost, map[string]string{"X-Ferrolho": "1", "Origin": "http://" + goodHost, "Cookie": o.cookie}, []byte("lixo")); rr.Code != 400 {
		t.Errorf("JSON inválido: %d, esperado 400", rr.Code)
	}

	o.mustOK("POST", "/api/render/key", map[string]any{"Label": "acme", "Key": "rnd_segredo"})
	_, out := o.call("GET", "/api/render/key", nil)
	if l, _ := out["labels"].([]any); len(l) != 1 || l[0] != "acme" {
		t.Fatalf("labels = %v", out["labels"])
	}

	rr, out := o.call("GET", "/api/render/services", nil)
	svcs, _ := out["services"].([]any)
	if rr.Code != 200 || len(svcs) != 1 {
		t.Fatalf("serviços: %d %s", rr.Code, rr.Body)
	}
	if s := svcs[0].(map[string]any); s["id"] != "srv-1" || s["key_label"] != "acme" || s["project"] != "Site" {
		t.Errorf("serviço = %v", s)
	}

	// diff/pull/push exigem ambiente ligado
	if rr, _ := o.call("GET", "/api/render/diff?project=app&env=prod", nil); rr.Code != 400 {
		t.Errorf("diff sem ligação: %d, esperado 400", rr.Code)
	}
	o.mustOK("POST", "/api/render/link", map[string]any{"Project": "app", "Env": "prod", "service_id": "srv-1", "workspace": "Acme", "key_label": "acme"})
	o.mustOK("POST", "/api/var", map[string]any{"Project": "app", "Env": "prod", "Key": "A", "Value": "local"})
	o.mustOK("POST", "/api/var", map[string]any{"Project": "app", "Env": "prod", "Key": "C", "Value": "3"})

	rr, out = o.call("GET", "/api/render/diff?project=app&env=prod", nil)
	if rr.Code != 200 || fmt.Sprint(out["added"]) != "[C]" || fmt.Sprint(out["changed"]) != "[A]" || fmt.Sprint(out["removed"]) != "[B]" {
		t.Errorf("diff: %d %s", rr.Code, rr.Body)
	}

	// push pede confirmação e envia as variáveis locais
	if rr, _ := o.call("POST", "/api/render/push", map[string]any{"Project": "app", "Env": "prod"}); rr.Code != 400 {
		t.Errorf("push sem confirmar: %d, esperado 400", rr.Code)
	}
	o.mustOK("POST", "/api/render/push", map[string]any{"Project": "app", "Env": "prod", "Confirm": true})
	if f.renderPut["A"] != "local" || f.renderPut["C"] != "3" {
		t.Errorf("enviado ao Render = %v", f.renderPut)
	}

	// pull traz as remotas por cima
	o.mustOK("POST", "/api/render/pull", map[string]any{"Project": "app", "Env": "prod"})
	if got := varValue(o, "app", "prod", "A"); got != "1" {
		t.Errorf("A depois do pull = %q, esperado 1", got)
	}
	if got := varValue(o, "app", "prod", "B"); got != "2" {
		t.Errorf("B depois do pull = %q, esperado 2", got)
	}

	// importar um serviço cria projeto/ambiente ligado
	if rr, _ := o.call("POST", "/api/render/import", map[string]any{"Project": "novo"}); rr.Code != 400 {
		t.Errorf("import incompleto: %d, esperado 400", rr.Code)
	}
	rr, out = o.call("POST", "/api/render/import", map[string]any{"Project": "novo", "Env": "prod", "service_id": "srv-1", "key_label": "acme", "Workspace": "Acme"})
	if rr.Code != 200 || out["imported"] != float64(2) {
		t.Errorf("import: %d %s", rr.Code, rr.Body)
	}

	// falha do Render vira 502, sem vazar a key
	f.fail = true
	for _, c := range []struct{ m, p string }{{"GET", "/api/render/diff?project=app&env=prod"}, {"POST", "/api/render/pull"}} {
		rr, _ := o.call(c.m, c.p, map[string]any{"Project": "app", "Env": "prod"})
		if rr.Code != 502 || strings.Contains(rr.Body.String(), "rnd_segredo") {
			t.Errorf("%s %s com Render fora: %d %s", c.m, c.p, rr.Code, rr.Body)
		}
	}
	if rr, _ := o.call("POST", "/api/render/push", map[string]any{"Project": "app", "Env": "prod", "Confirm": true}); rr.Code != 502 {
		t.Errorf("push com Render fora: %d, esperado 502", rr.Code)
	}

	// import-all
	f.fail = false
	if rr, _ := o.call("POST", "/api/render/import-all", map[string]any{"on_conflict": "bobagem"}); rr.Code != 400 {
		t.Errorf("import-all com modo inválido: %d, esperado 400", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/render/import-all", map[string]any{"on_conflict": "keep"}); rr.Code != 200 {
		t.Errorf("import-all: %d %s", rr.Code, rr.Body)
	}

	o.mustOK("DELETE", "/api/render/key", map[string]any{"Label": "acme"})
	if rr, _ := o.call("GET", "/api/render/services", nil); rr.Code != 400 {
		t.Errorf("serviços sem key: %d, esperado 400", rr.Code)
	}
}

func TestConnectorsAPI(t *testing.T) {
	f := &hostingFake{vercelEV: []map[string]any{
		{"key": "A", "value": "1", "target": []string{"production"}},
		{"key": "P", "value": "so-preview", "target": []string{"preview"}},
	}}
	useHostingFake(t, f)
	o := newOpened(t)

	rr, _ := o.call("GET", "/api/connectors", nil)
	var list []map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &list)
	if rr.Code != 200 || len(list) < 2 || list[0]["id"] != "render" {
		t.Fatalf("lista: %d %s", rr.Code, rr.Body)
	}

	for _, c := range []struct {
		p string
		b map[string]any
	}{
		{"/api/connectors/enable", map[string]any{"ID": "inexistente"}},
		{"/api/connectors/account", map[string]any{"ID": "render", "Label": "x", "Token": "t"}},
		{"/api/connectors/link", map[string]any{"ID": "inexistente"}},
		{"/api/connectors/import-all", map[string]any{"ID": "vercel", "on_conflict": "bobagem"}},
		{"/api/connectors/pull", map[string]any{}},
	} {
		if rr, _ := o.call("POST", c.p, c.b); rr.Code != 400 {
			t.Errorf("%s com pedido inválido: %d, esperado 400", c.p, rr.Code)
		}
	}
	if rr, _ := o.call("GET", "/api/connectors/services?id=vercel", nil); rr.Code != 502 {
		t.Errorf("serviços sem token: %d, esperado 502", rr.Code)
	}

	o.mustOK("POST", "/api/connectors/account", map[string]any{"ID": "vercel", "Label": "pessoal", "Token": "vtok_segredo"})
	rr, out := o.call("GET", "/api/connectors/services?id=vercel", nil)
	svcs, _ := out["services"].([]any)
	if rr.Code != 200 || len(svcs) != 2 {
		t.Fatalf("serviços: %d %s", rr.Code, rr.Body)
	}

	o.mustOK("POST", "/api/connectors/link", map[string]any{"Project": "loja", "Env": "prod", "ID": "vercel", "ServiceID": "|p1|production", "Account": "pessoal", "Name": "loja · production"})
	o.mustOK("POST", "/api/var", map[string]any{"Project": "loja", "Env": "prod", "Key": "A", "Value": "local"})
	o.mustOK("POST", "/api/var", map[string]any{"Project": "loja", "Env": "prod", "Key": "Z", "Value": "9"})

	rr, out = o.call("GET", "/api/connectors/diff?project=loja&env=prod", nil)
	if rr.Code != 200 || fmt.Sprint(out["changed"]) != "[A]" || fmt.Sprint(out["added"]) != "[Z]" || fmt.Sprint(out["removed"]) != "[]" {
		t.Errorf("diff: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.call("GET", "/api/connectors/diff?project=loja&env=nenhum", nil); rr.Code != 400 {
		t.Errorf("diff de ambiente inexistente: %d, esperado 400", rr.Code)
	}

	if rr, _ := o.call("POST", "/api/connectors/push", map[string]any{"Project": "loja", "Env": "prod"}); rr.Code != 400 {
		t.Errorf("push sem confirmar: %d, esperado 400", rr.Code)
	}
	o.mustOK("POST", "/api/connectors/push", map[string]any{"Project": "loja", "Env": "prod", "Confirm": true})
	if len(f.vercelPost) != 1 || !strings.Contains(f.vercelPost[0], `"local"`) {
		t.Errorf("enviado à Vercel = %v", f.vercelPost)
	}

	o.mustOK("POST", "/api/connectors/pull", map[string]any{"Project": "loja", "Env": "prod"})
	if got := varValue(o, "loja", "prod", "A"); got != "1" {
		t.Errorf("A depois do pull = %q, esperado 1", got)
	}

	rr, out = o.call("POST", "/api/connectors/import-all", map[string]any{"ID": "vercel", "on_conflict": "update"})
	if rr.Code != 200 || out["results"] == nil {
		t.Errorf("import-all: %d %s", rr.Code, rr.Body)
	}

	f.fail = true
	if rr, _ := o.call("GET", "/api/connectors/diff?project=loja&env=prod", nil); rr.Code != 502 || strings.Contains(rr.Body.String(), "vtok_segredo") {
		t.Errorf("diff com Vercel fora: %d %s", rr.Code, rr.Body)
	}
	if rr, _ := o.call("POST", "/api/connectors/push", map[string]any{"Project": "loja", "Env": "prod", "Confirm": true}); rr.Code != 502 {
		t.Errorf("push com Vercel fora: %d, esperado 502", rr.Code)
	}
	if rr, _ := o.call("POST", "/api/connectors/import-all", map[string]any{"ID": "vercel"}); rr.Code != 502 {
		t.Errorf("import-all com Vercel fora: %d, esperado 502", rr.Code)
	}

	o.mustOK("DELETE", "/api/connectors/account", map[string]any{"ID": "vercel", "Label": "pessoal"})
}
