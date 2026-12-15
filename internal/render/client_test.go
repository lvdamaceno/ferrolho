package render

import (
	"context"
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

// fake é um Render falso. Cada chave de API enxerga os seus próprios serviços.
type fake struct {
	mu       sync.Mutex
	owners   map[string]string              // id -> nome ("" = a listagem de workspaces falha)
	services map[string][]map[string]string // chave de API -> serviços (id, name, ownerId, environmentId)
	badKeys  map[string]bool                // chaves que recebem 401
	projects int                            // status HTTP de /projects (0 = normal)
	puts     []string                       // corpos recebidos em PUT
	putPaths []string
	calls    []string
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	p := strings.TrimPrefix(r.URL.Path, "/v1")
	f.calls = append(f.calls, r.Method+" "+p+"?"+r.URL.RawQuery)
	if f.badKeys[key] {
		http.Error(w, `{"message":"bad key `+key+`"}`, 401)
		return
	}
	switch {
	case p == "/owners":
		if f.owners == nil {
			http.Error(w, "negado", 403)
			return
		}
		var out []map[string]any
		for id, n := range f.owners {
			out = append(out, map[string]any{"owner": map[string]string{"id": id, "name": n}})
		}
		_ = json.NewEncoder(w).Encode(out)
	case p == "/services" && r.Method == "GET":
		all := f.services[key]
		start := 0
		if c := r.URL.Query().Get("cursor"); c != "" {
			fmt.Sscanf(c, "c%d", &start)
		}
		end := min(start+100, len(all))
		var out []map[string]any
		for i := start; i < end; i++ {
			out = append(out, map[string]any{"cursor": fmt.Sprintf("c%d", i+1), "service": all[i]})
		}
		_ = json.NewEncoder(w).Encode(out)
	case p == "/projects":
		if f.projects != 0 {
			http.Error(w, "sem permissão", f.projects)
			return
		}
		_, _ = w.Write([]byte(`[{"cursor":"c","project":{"id":"prj-1","name":"Site"}}]`))
	case p == "/environments":
		_, _ = w.Write([]byte(`[{"cursor":"c","environment":{"id":"evm-1","name":"production","projectId":"prj-1"}}]`))
	case strings.HasSuffix(p, "/env-vars") && r.Method == "PUT":
		b, _ := io.ReadAll(r.Body)
		f.puts = append(f.puts, string(b))
		f.putPaths = append(f.putPaths, r.URL.EscapedPath())
		_, _ = w.Write([]byte("[]"))
	case strings.HasSuffix(p, "/env-vars"):
		n := 120
		start := 0
		if c := r.URL.Query().Get("cursor"); c != "" {
			fmt.Sscanf(c, "c%d", &start)
		}
		end := min(start+100, n)
		var out []map[string]any
		for i := start; i < end; i++ {
			out = append(out, map[string]any{"cursor": fmt.Sprintf("c%d", i+1), "envVar": map[string]string{"key": fmt.Sprintf("K%03d", i), "value": "v"}})
		}
		_ = json.NewEncoder(w).Encode(out)
	default:
		http.NotFound(w, r)
	}
}

func svc(id, name, owner string) map[string]string {
	return map[string]string{"id": id, "name": name, "type": "web_service", "ownerId": owner}
}

func client(t *testing.T, f *fake, key string) *Client {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := New(key)
	c.Base = srv.URL
	return c
}

// AllServices usa o endereço real; redirecionamos o transporte padrão para o fake.
type rewrite struct {
	to   *url.URL
	next http.RoundTripper
}

func (rw rewrite) RoundTrip(r *http.Request) (*http.Response, error) {
	r2 := r.Clone(r.Context())
	r2.URL.Scheme, r2.URL.Host = rw.to.Scheme, rw.to.Host
	return rw.next.RoundTrip(r2)
}

func useFake(t *testing.T, f *fake) {
	t.Helper()
	srv := httptest.NewServer(f)
	u, _ := url.Parse(srv.URL)
	old := http.DefaultTransport
	http.DefaultTransport = rewrite{u, old}
	t.Cleanup(func() { http.DefaultTransport = old; srv.Close() })
}

func TestServicesSortedWithOwnerNames(t *testing.T) {
	f := &fake{owners: map[string]string{"own-1": "Acme", "own-2": "Zeta"}, services: map[string][]map[string]string{"k": {
		svc("s3", "zebra", "own-2"), svc("s2", "beta", "own-1"), svc("s1", "alfa", "own-1"), svc("s4", "órfão", "own-9"),
	}}}
	got, err := client(t, f, "k").Services(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, s := range got {
		order = append(order, s.OwnerName+"/"+s.Name)
	}
	want := "Acme/alfa Acme/beta Zeta/zebra own-9/órfão"
	if strings.Join(order, " ") != want {
		t.Errorf("ordem = %v, esperado %s", order, want)
	}
}

// Chave restrita que não pode listar workspaces: os serviços ainda aparecem, com o id no lugar do nome.
func TestServicesWithoutOwnersPermission(t *testing.T) {
	f := &fake{services: map[string][]map[string]string{"k": {svc("s1", "api", "own-1")}}}
	got, err := client(t, f, "k").Services(context.Background())
	if err != nil || len(got) != 1 || got[0].OwnerName != "own-1" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestPaginationFollowsCursor(t *testing.T) {
	var many []map[string]string
	for i := 0; i < 130; i++ {
		many = append(many, svc(fmt.Sprintf("s%03d", i), fmt.Sprintf("n%03d", i), "own-1"))
	}
	f := &fake{owners: map[string]string{"own-1": "Acme"}, services: map[string][]map[string]string{"k": many}}
	c := client(t, f, "k")
	got, err := c.Services(context.Background())
	if err != nil || len(got) != 130 {
		t.Fatalf("serviços: %d %v, esperado 130", len(got), err)
	}
	vars, err := c.EnvVars(context.Background(), "srv-1")
	if err != nil || len(vars) != 120 {
		t.Fatalf("variáveis: %d %v, esperado 120", len(vars), err)
	}
}

// SetEnvVars SUBSTITUI tudo no Render: o corpo tem de ser exatamente o que foi pedido, em ordem estável.
func TestSetEnvVarsBodyIsExactAndStable(t *testing.T) {
	f := &fake{}
	c := client(t, f, "k")
	if err := c.SetEnvVars(context.Background(), "srv-1", map[string]string{"Z": "9", "A": "1", "M": "5"}); err != nil {
		t.Fatal(err)
	}
	want := `[{"key":"A","value":"1"},{"key":"M","value":"5"},{"key":"Z","value":"9"}]`
	if len(f.puts) != 1 || strings.TrimSpace(f.puts[0]) != want {
		t.Errorf("corpo = %v, esperado %s", f.puts, want)
	}
	// um id com barra não pode virar outro caminho
	if err := c.SetEnvVars(context.Background(), "srv/../../x", map[string]string{"A": "1"}); err != nil {
		t.Fatal(err)
	}
	if got := f.putPaths[1]; strings.Contains(got, "/../") || !strings.Contains(got, "%2F") {
		t.Errorf("o id do serviço não foi escapado: %s", got)
	}
}

func TestErrorsNeverLeakTheKey(t *testing.T) {
	const key = "rnd_chave_secreta_123"
	f := &fake{badKeys: map[string]bool{key: true}}
	_, err := client(t, f, key).Services(context.Background())
	if err == nil || strings.Contains(err.Error(), key) {
		t.Fatalf("401: %v (a chave não pode aparecer)", err)
	}
	// resposta de erro enorme é cortada
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, strings.Repeat("x", 5000), 500)
	}))
	defer big.Close()
	c := New("k")
	c.Base = big.URL
	_, err = c.EnvVars(context.Background(), "s")
	if err == nil || len(err.Error()) > 300 {
		t.Errorf("erro 500: tamanho %d, esperado curto: %.80v", len(fmt.Sprint(err)), err)
	}
	// 200 com lixo também vira erro
	junk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("<html>")) }))
	defer junk.Close()
	c.Base = junk.URL
	if _, err := c.EnvVars(context.Background(), "s"); err == nil {
		t.Error("resposta que não é JSON deveria falhar")
	}
}

func TestAllServicesDedupesAndKeepsGoing(t *testing.T) {
	f := &fake{
		owners: map[string]string{"own-1": "Acme"},
		services: map[string][]map[string]string{
			"keyA": {svc("s1", "api", "own-1"), svc("s2", "web", "own-1")},
			"keyB": {svc("s2", "web", "own-1"), svc("s3", "job", "own-7")},
		},
		badKeys: map[string]bool{"keyC": true},
	}
	useFake(t, f)
	got, errs := AllServices(context.Background(), []Keyed{{"Pessoal", "keyA"}, {"Quebrada", "keyC"}, {"Time", "keyB"}})
	if len(got) != 3 {
		t.Fatalf("serviços = %d, esperado 3 (s2 não pode duplicar): %+v", len(got), got)
	}
	labels := map[string]string{}
	for _, s := range got {
		labels[s.ID] = s.KeyLabel
	}
	if labels["s2"] != "Pessoal" || labels["s3"] != "Time" {
		t.Errorf("rótulos das chaves: %v", labels)
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "Quebrada") || strings.Contains(errs[0].Error(), "keyC") {
		t.Errorf("erros: %v (deve citar o rótulo e nunca a chave)", errs)
	}
	for _, s := range got {
		if s.ID == "s3" && s.OwnerName != "Time" {
			t.Errorf("workspace sem nome deveria usar o rótulo da chave, veio %q", s.OwnerName)
		}
	}
}

// Sem permissão para projetos: os serviços continuam vindo, e o erro explica como resolver.
func TestAllServicesAnnotateFailureKeepsServices(t *testing.T) {
	s := svc("s1", "api", "own-1")
	s["environmentId"] = "evm-1"
	f := &fake{owners: map[string]string{"own-1": "Acme"}, services: map[string][]map[string]string{"k": {s}}, projects: 403}
	useFake(t, f)
	got, errs := AllServices(context.Background(), []Keyed{{"Acme", "k"}})
	if len(got) != 1 || len(errs) != 1 || !strings.Contains(errs[0].Error(), "Projects and environments") {
		t.Fatalf("%+v %v", got, errs)
	}
}

func TestDiffEmpty(t *testing.T) {
	if !Compare(map[string]string{"A": "1"}, map[string]string{"A": "1"}).Empty() {
		t.Error("iguais deveriam dar diff vazio")
	}
	if Compare(map[string]string{"A": "1"}, nil).Empty() {
		t.Error("variável a mais não pode dar diff vazio")
	}
}
