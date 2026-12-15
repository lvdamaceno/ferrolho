package renderimport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

const renderKey = "rnd_chave_super_secreta"

// fakeRender responde no lugar da API real do Render; os testes redirecionam o http.DefaultTransport para ele.
type fakeRender struct {
	mu       sync.Mutex
	services []map[string]string    // id, name
	vars     map[string][][2]string // id do serviço -> pares chave/valor
	fail     map[string]int         // id do serviço -> status HTTP ao ler variáveis
	listCode int                    // se != 0, a listagem de serviços falha com esse status
	seen     []string
}

func (f *fakeRender) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, r.Header.Get("Authorization"))
	p := strings.TrimPrefix(r.URL.Path, "/v1")
	switch {
	case p == "/owners":
		_, _ = w.Write([]byte(`[{"owner":{"id":"own-1","name":"Acme"}}]`))
	case p == "/services":
		if f.listCode != 0 {
			http.Error(w, `{"message":"negado"}`, f.listCode)
			return
		}
		var out []map[string]any
		for _, s := range f.services {
			out = append(out, map[string]any{"cursor": "c", "service": map[string]string{"id": s["id"], "name": s["name"], "type": "web_service", "ownerId": "own-1"}})
		}
		_ = json.NewEncoder(w).Encode(out)
	case strings.HasPrefix(p, "/services/") && strings.HasSuffix(p, "/env-vars"):
		id := strings.TrimSuffix(strings.TrimPrefix(p, "/services/"), "/env-vars")
		if code := f.fail[id]; code != 0 {
			http.Error(w, `{"message":"quebrou"}`, code)
			return
		}
		var out []map[string]any
		for _, kv := range f.vars[id] {
			out = append(out, map[string]any{"cursor": "c", "envVar": map[string]string{"key": kv[0], "value": kv[1]}})
		}
		_ = json.NewEncoder(w).Encode(out)
	default:
		http.NotFound(w, r)
	}
}

type rewrite struct {
	to   *url.URL
	next http.RoundTripper
}

func (rw rewrite) RoundTrip(r *http.Request) (*http.Response, error) {
	r2 := r.Clone(r.Context())
	r2.URL.Scheme, r2.URL.Host = rw.to.Scheme, rw.to.Host
	return rw.next.RoundTrip(r2)
}

func useFake(t *testing.T, f *fakeRender) {
	t.Helper()
	srv := httptest.NewServer(f)
	u, _ := url.Parse(srv.URL)
	old := http.DefaultTransport
	http.DefaultTransport = rewrite{u, old}
	t.Cleanup(func() { http.DefaultTransport = old; srv.Close() })
}

func newVault(t *testing.T, withKey bool) *vault.Vault {
	t.Helper()
	v, err := vault.Create(filepath.Join(t.TempDir(), "v.db"), "correct horse battery staple", vault.KDFParams{Time: 1, MemoryKiB: 8, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	if withKey {
		if err := v.Update(func(d *vault.Data) error { return d.SetRenderKey("Acme", renderKey) }); err != nil {
			t.Fatal(err)
		}
	}
	return v
}

func twoServices() *fakeRender {
	return &fakeRender{
		services: []map[string]string{{"id": "srv-aaaaa", "name": "api"}, {"id": "srv-bbbbb", "name": "web"}},
		vars: map[string][][2]string{
			"srv-aaaaa": {{"A", "1"}, {"B", "2"}},
			"srv-bbbbb": {{"C", "3"}},
		},
		fail: map[string]int{},
	}
}

func val(v *vault.Vault, project, env, key string) (string, bool) {
	var out string
	var ok bool
	_ = v.View(func(d *vault.Data) error {
		if p := d.Projects[project]; p != nil {
			if e := p.Envs[env]; e != nil {
				if s := e.Vars[key]; s != nil {
					out, ok = s.Value, true
				}
			}
		}
		return nil
	})
	return out, ok
}

func TestAllWithoutKey(t *testing.T) {
	if _, err := All(context.Background(), newVault(t, false), vault.VarImportOptions{}); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Errorf("sem key: %v", err)
	}
}

func TestAllImportsServices(t *testing.T) {
	f := twoServices()
	useFake(t, f)
	v := newVault(t, true)
	rep, err := All(context.Background(), v, vault.VarImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 2 || len(rep.Errors) != 0 {
		t.Fatalf("relatório: %+v", rep)
	}
	if x, _ := val(v, NoProject, "api", "A"); x != "1" {
		t.Errorf("A = %q", x)
	}
	if x, _ := val(v, NoProject, "web", "C"); x != "3" {
		t.Errorf("C = %q", x)
	}
	_ = v.View(func(d *vault.Data) error {
		p := d.Projects[NoProject]
		if p.Group != "Acme" {
			t.Errorf("grupo = %q", p.Group)
		}
		if e := p.Envs["api"]; e.RenderServiceID != "srv-aaaaa" || e.RenderKeyLabel != "Acme" || e.RenderWorkspace != "Acme" {
			t.Errorf("vínculo: %+v", e)
		}
		return nil
	})
	for _, a := range f.seen {
		if a != "Bearer "+renderKey {
			t.Errorf("Authorization = %q", a)
		}
	}
}

// Importar de novo não duplica nada, e o que já existia é movido para o lugar certo em vez de copiado.
func TestAllMovesEarlierImportedEnv(t *testing.T) {
	useFake(t, twoServices())
	v := newVault(t, true)
	_ = v.Update(func(d *vault.Data) error {
		e, _ := d.EnsureEnv("api-antigo", "x")
		e.RenderServiceID = "srv-aaaaa"
		return d.SetVar("api-antigo", "x", "LOCAL", "so-aqui")
	})
	if _, err := All(context.Background(), v, vault.VarImportOptions{}); err != nil {
		t.Fatal(err)
	}
	if x, _ := val(v, NoProject, "api", "LOCAL"); x != "so-aqui" {
		t.Errorf("a variável local sumiu na mudança: %q", x)
	}
	_ = v.View(func(d *vault.Data) error {
		if _, ok := d.Projects["api-antigo"]; ok {
			t.Error("o projeto antigo, agora vazio, deveria ter sido removido")
		}
		n := 0
		for _, p := range d.Projects {
			for _, e := range p.Envs {
				if e.RenderServiceID == "srv-aaaaa" {
					n++
				}
			}
		}
		if n != 1 {
			t.Errorf("o serviço aparece em %d ambientes, esperado 1", n)
		}
		return nil
	})
}

// Um nome já usado por OUTRO serviço não pode ser engolido.
func TestAllSameNameOtherServiceGetsSuffix(t *testing.T) {
	useFake(t, twoServices())
	v := newVault(t, true)
	_ = v.Update(func(d *vault.Data) error {
		e, _ := d.EnsureEnv(NoProject, "api")
		e.RenderServiceID = "srv-OUTRO"
		return d.SetVar(NoProject, "api", "DO_OUTRO", "intacto")
	})
	if _, err := All(context.Background(), v, vault.VarImportOptions{}); err != nil {
		t.Fatal(err)
	}
	if x, _ := val(v, NoProject, "api", "DO_OUTRO"); x != "intacto" {
		t.Errorf("o ambiente do outro serviço foi alterado: %q", x)
	}
	if x, _ := val(v, NoProject, "api-aaaaa", "A"); x != "1" {
		t.Errorf("o serviço novo deveria ir para api-aaaaa (sufixo do id)")
	}
}

func TestAllConflictsKeepOrUpdate(t *testing.T) {
	useFake(t, twoServices())
	v := newVault(t, true)
	_ = v.Update(func(d *vault.Data) error { return d.SetVar(NoProject, "api", "A", "local") })
	rep, err := All(context.Background(), v, vault.VarImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if x, _ := val(v, NoProject, "api", "A"); x != "local" {
		t.Errorf("o valor local foi sobrescrito: %q", x)
	}
	var conf int
	for _, l := range rep.Results {
		conf += l.Conflicts
	}
	if conf != 1 {
		t.Errorf("conflitos = %d, esperado 1", conf)
	}
	if _, err := All(context.Background(), v, vault.VarImportOptions{OnConflict: vault.VarUpdate}); err != nil {
		t.Fatal(err)
	}
	if x, _ := val(v, NoProject, "api", "A"); x != "1" {
		t.Errorf("com update o valor do Render deveria vencer: %q", x)
	}
}

func TestAllOneServiceFails(t *testing.T) {
	f := twoServices()
	f.fail["srv-bbbbb"] = 500
	useFake(t, f)
	v := newVault(t, true)
	rep, err := All(context.Background(), v, vault.VarImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var okN, errN int
	for _, l := range rep.Results {
		if l.Error != "" {
			errN++
			if strings.Contains(l.Error, renderKey) {
				t.Error("o erro contém a API key")
			}
		} else {
			okN++
		}
	}
	if okN != 1 || errN != 1 {
		t.Fatalf("ok=%d erro=%d, esperado 1 e 1: %+v", okN, errN, rep.Results)
	}
	if x, _ := val(v, NoProject, "api", "A"); x != "1" {
		t.Error("o serviço saudável deveria ter sido importado")
	}
}

func TestAllListFailureIsReportedWithoutLeak(t *testing.T) {
	f := twoServices()
	f.listCode = 401
	useFake(t, f)
	rep, err := All(context.Background(), newVault(t, true), vault.VarImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 0 || len(rep.Errors) != 1 {
		t.Fatalf("relatório: %+v", rep)
	}
	if strings.Contains(rep.Errors[0], renderKey) {
		t.Error("o erro contém a API key")
	}
}

func TestSafeName(t *testing.T) {
	for in, want := range map[string]string{
		"api":                   "api",
		"../../x":               "x",
		"a/b:c":                 "a-b-c",
		"":                      "servico",
		"///":                   "servico",
		strings.Repeat("x", 80): strings.Repeat("x", 64),
		strings.Repeat("ç", 70): strings.Repeat("ç", 64),
	} {
		if got := SafeName(in); got != want {
			t.Errorf("SafeName(%q) = %q, esperado %q", in, got, want)
		}
	}
}
