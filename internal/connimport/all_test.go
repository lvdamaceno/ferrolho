package connimport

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

const netlifyToken = "nfp_token_super_secreto"

// fakeNetlify responde no lugar da API real da Netlify. Os testes redirecionam o http.DefaultTransport para ele,
// então o código de produção (que usa o endereço real) roda inteiro, sem rede.
type fakeNetlify struct {
	mu     sync.Mutex
	sites  []map[string]string // id, name
	vars   map[string]string   // site id -> JSON de variáveis
	fail   map[string]int      // site id -> status HTTP de erro ao ler variáveis
	badTok bool
	seen   []string // Authorization recebidos
}

func (f *fakeNetlify) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, r.Header.Get("Authorization"))
	if f.badTok {
		http.Error(w, `{"message":"Unauthorized"}`, 401)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/api/v1")
	switch {
	case p == "/accounts":
		_, _ = w.Write([]byte(`[{"id":"a1","slug":"acme","name":"Acme"}]`))
	case p == "/sites":
		var out []map[string]string
		for _, s := range f.sites {
			out = append(out, map[string]string{"id": s["id"], "name": s["name"], "account_slug": "acme", "account_name": "Acme"})
		}
		_ = json.NewEncoder(w).Encode(out)
	case strings.HasPrefix(p, "/accounts/a1/env"):
		site := r.URL.Query().Get("site_id")
		if code := f.fail[site]; code != 0 {
			http.Error(w, `{"message":"quebrou"}`, code)
			return
		}
		_, _ = w.Write([]byte(f.vars[site]))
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

func useFake(t *testing.T, f *fakeNetlify) {
	t.Helper()
	srv := httptest.NewServer(f)
	u, _ := url.Parse(srv.URL)
	old := http.DefaultTransport
	http.DefaultTransport = rewrite{u, old}
	t.Cleanup(func() { http.DefaultTransport = old; srv.Close() })
}

func newVault(t *testing.T, enable bool) *vault.Vault {
	t.Helper()
	v, err := vault.Create(filepath.Join(t.TempDir(), "v.db"), "correct horse battery staple", vault.KDFParams{Time: 1, MemoryKiB: 8, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Update(func(d *vault.Data) error {
		if err := d.SetConnectorAccount("netlify", "Pessoal", netlifyToken); err != nil {
			return err
		}
		d.SetConnectorEnabled("netlify", enable)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return v
}

func twoSites() *fakeNetlify {
	return &fakeNetlify{
		sites: []map[string]string{{"id": "s1", "name": "site-a"}, {"id": "s2", "name": "site-b"}},
		vars: map[string]string{
			"s1": `[{"key":"A","values":[{"value":"1","context":"all"}]},{"key":"B","values":[{"value":"2","context":"production"}]},{"key":"VAZIA","values":[{"value":"","context":"all"}]}]`,
			"s2": `[{"key":"C","values":[{"value":"3","context":"all"}]}]`,
		},
		fail: map[string]int{},
	}
}

func envVal(v *vault.Vault, project, env, key string) (string, bool) {
	var val string
	var ok bool
	_ = v.View(func(d *vault.Data) error {
		if p := d.Projects[project]; p != nil {
			if e := p.Envs[env]; e != nil {
				if s := e.Vars[key]; s != nil {
					val, ok = s.Value, true
				}
			}
		}
		return nil
	})
	return val, ok
}

func TestAllImportsEveryService(t *testing.T) {
	f := twoSites()
	useFake(t, f)
	v := newVault(t, true)
	rep, err := All(context.Background(), v, "netlify", vault.VarImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 2 || len(rep.Errors) != 0 {
		t.Fatalf("relatório: %+v", rep)
	}
	for _, l := range rep.Results {
		if l.Error != "" || l.Skipped != 0 {
			t.Errorf("linha com problema: %+v", l)
		}
	}
	if x, _ := envVal(v, NoProject, "site-a", "A"); x != "1" {
		t.Errorf("A = %q", x)
	}
	if x, _ := envVal(v, NoProject, "site-a", "B"); x != "2" {
		t.Errorf("B = %q (contexto production deve valer)", x)
	}
	if _, ok := envVal(v, NoProject, "site-a", "VAZIA"); ok {
		t.Error("variável sem valor (secreta na plataforma) não deveria ser importada")
	}
	if x, _ := envVal(v, NoProject, "site-b", "C"); x != "3" {
		t.Errorf("C = %q", x)
	}
	_ = v.View(func(d *vault.Data) error {
		if g := d.Projects[NoProject].Group; g != "Netlify · Acme" {
			t.Errorf("grupo = %q", g)
		}
		l := d.Projects[NoProject].Envs["site-a"].Link
		if l == nil || l.Connector != "netlify" || l.ServiceID != "a1|s1" || l.Account != "Pessoal" {
			t.Errorf("link = %+v", l)
		}
		return nil
	})
	for _, a := range f.seen {
		if a != "Bearer "+netlifyToken {
			t.Errorf("Authorization = %q", a)
		}
	}
}

// Por padrão nada é sobrescrito em silêncio; só com "update" o valor da plataforma vence.
func TestAllConflictsKeepOrUpdate(t *testing.T) {
	useFake(t, twoSites())
	v := newVault(t, true)
	if err := v.Update(func(d *vault.Data) error { return d.SetVar(NoProject, "site-a", "A", "valor-local") }); err != nil {
		t.Fatal(err)
	}
	rep, err := All(context.Background(), v, "netlify", vault.VarImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if x, _ := envVal(v, NoProject, "site-a", "A"); x != "valor-local" {
		t.Errorf("o valor local foi sobrescrito: %q", x)
	}
	var conf int
	for _, l := range rep.Results {
		conf += l.Conflicts
	}
	if conf != 1 {
		t.Errorf("conflitos = %d, esperado 1", conf)
	}
	if _, err := All(context.Background(), v, "netlify", vault.VarImportOptions{OnConflict: vault.VarUpdate}); err != nil {
		t.Fatal(err)
	}
	if x, _ := envVal(v, NoProject, "site-a", "A"); x != "1" {
		t.Errorf("com update o valor da plataforma deveria vencer: %q", x)
	}
}

// Um serviço que falha não derruba os outros, e o erro nunca carrega o token.
func TestAllOneServiceFails(t *testing.T) {
	f := twoSites()
	f.fail["s2"] = 500
	useFake(t, f)
	v := newVault(t, true)
	rep, err := All(context.Background(), v, "netlify", vault.VarImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var okN, errN int
	for _, l := range rep.Results {
		if l.Error != "" {
			errN++
			if strings.Contains(l.Error, netlifyToken) {
				t.Error("o erro contém o token")
			}
		} else {
			okN++
		}
	}
	if okN != 1 || errN != 1 {
		t.Fatalf("ok=%d erro=%d, esperado 1 e 1: %+v", okN, errN, rep.Results)
	}
	if x, _ := envVal(v, NoProject, "site-a", "A"); x != "1" {
		t.Error("o serviço saudável deveria ter sido importado")
	}
}

// Dois serviços com o mesmo nome não podem se fundir num ambiente só.
func TestAllSameNameDifferentServicesStaySeparate(t *testing.T) {
	f := twoSites()
	f.sites = []map[string]string{{"id": "s1", "name": "web"}, {"id": "s2", "name": "web"}}
	useFake(t, f)
	v := newVault(t, true)
	if _, err := All(context.Background(), v, "netlify", vault.VarImportOptions{}); err != nil {
		t.Fatal(err)
	}
	_ = v.View(func(d *vault.Data) error {
		if n := len(d.Projects[NoProject].Envs); n != 2 {
			t.Errorf("ambientes = %d, esperado 2 (sem fusão)", n)
		}
		return nil
	})
}

func TestListServicesErrors(t *testing.T) {
	ctx := context.Background()
	if _, _, err := ListServices(ctx, newVault(t, true), "nao-existe"); err == nil {
		t.Error("conector desconhecido deveria falhar")
	}
	// desligado: não pode sair nenhuma requisição (nem com o token guardado)
	f := twoSites()
	useFake(t, f)
	if _, _, err := ListServices(ctx, newVault(t, false), "netlify"); err == nil || !strings.Contains(err.Error(), "desligado") {
		t.Errorf("conector desligado: %v", err)
	}
	f.mu.Lock()
	if len(f.seen) != 0 {
		t.Errorf("conector desligado fez %d requisição(ões)", len(f.seen))
	}
	f.badTok = true
	f.mu.Unlock()
	_, warns, err := ListServices(ctx, newVault(t, true), "netlify")
	if err == nil || len(warns) == 0 {
		t.Fatalf("token recusado deveria falhar: %v %v", err, warns)
	}
	if strings.Contains(err.Error(), netlifyToken) || strings.Contains(strings.Join(warns, " "), netlifyToken) {
		t.Error("o token apareceu na mensagem de erro")
	}
}

func TestAllRefusesWriteOnlyAndUnknown(t *testing.T) {
	v := newVault(t, true)
	if _, err := All(context.Background(), v, "fly", vault.VarImportOptions{}); err == nil || !strings.Contains(err.Error(), "não permite ler") {
		t.Errorf("fly (só envio): %v", err)
	}
	if _, err := All(context.Background(), v, "nao-existe", vault.VarImportOptions{}); err == nil {
		t.Error("conector desconhecido deveria falhar")
	}
}

func TestResolveErrors(t *testing.T) {
	v := newVault(t, true)
	_ = v.Update(func(d *vault.Data) error {
		_, _ = d.EnsureEnv("p", "sem-link")
		e, _ := d.EnsureEnv("p", "estranho")
		e.Link = &vault.Link{Connector: "plataforma-x", ServiceID: "1", Account: "Pessoal"}
		e2, _ := d.EnsureEnv("p", "sem-token")
		e2.Link = &vault.Link{Connector: "netlify", ServiceID: "a1|s1", Account: "Outra"}
		for env, want := range map[string]string{"sem-link": "não ligado", "estranho": "desconhecido", "sem-token": "token", "nao-existe": ""} {
			_, err := Resolve(d, "p", env)
			if err == nil || (want != "" && !strings.Contains(err.Error(), want)) {
				t.Errorf("Resolve(%s): %v, esperado erro com %q", env, err, want)
			}
		}
		return nil
	})
}

func TestSafeNames(t *testing.T) {
	for in, want := range map[string]string{
		"meu-app":                     "meu-app",
		"../../etc/passwd":            "etc-passwd",
		"  .oculto":                   "oculto",
		"a/b\\c:d":                    "a-b-c-d",
		"":                            "padrao",
		"///":                         "padrao",
		"café São":                    "café São",
		strings.Repeat("x", 100):      strings.Repeat("x", 64),
		strings.Repeat("ç", 70) + "_": strings.Repeat("ç", 64),
	} {
		if got := safe(in, "padrao"); got != want {
			t.Errorf("safe(%q) = %q, esperado %q", in, got, want)
		}
	}
}
