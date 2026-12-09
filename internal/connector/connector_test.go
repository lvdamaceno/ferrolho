package connector

import (
	"context"
	crand "crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/nacl/box"
)

type rec struct {
	method, path, query, auth, body string
}

// mock serves canned JSON by "METHOD /path" and records calls.
func mock(t *testing.T, routes map[string]string) (*httptest.Server, *[]rec) {
	var calls []rec
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, rec{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Authorization"), string(b)})
		resp, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			// GraphQL: route by operation keyword
			for k, v := range routes {
				if strings.HasPrefix(k, "GQL ") && strings.Contains(string(b), k[4:]) {
					w.Write([]byte(v))
					return
				}
			}
			http.Error(w, "no route", 404)
			return
		}
		w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func find(calls []rec, method, path string) *rec {
	for i := range calls {
		if calls[i].method == method && calls[i].path == path {
			return &calls[i]
		}
	}
	return nil
}

var ctx = context.Background()

func TestVercel(t *testing.T) {
	srv, calls := mock(t, map[string]string{
		"GET /v2/teams":                `{"teams":[{"id":"team_1","slug":"acme","name":"Acme"}]}`,
		"GET /v9/projects":             `{"projects":[{"id":"prj_1","name":"site"}],"pagination":{}}`,
		"GET /v9/projects/prj_1/env":   `{"envs":[{"key":"A","value":"1","target":["production","preview"]},{"key":"B","value":"2","target":["preview"]},{"key":"S","value":"","target":["production"]}]}`,
		"POST /v10/projects/prj_1/env": `{}`,
	})
	c := NewVercel(srv.URL)
	svcs, err := c.Services(ctx, "tok")
	if err != nil || len(svcs) != 4 { // 2 scopes x (production, preview)
		t.Fatalf("services: %v %+v", err, svcs)
	}
	s := Service{ID: "|prj_1|production"}
	v, err := c.GetVars(ctx, "tok", s)
	if err != nil || len(v) != 1 || v["A"] != "1" {
		t.Fatalf("vars: %v %v", err, v)
	}
	if err := c.SetVars(ctx, "tok", s, map[string]string{"X": "y"}); err != nil {
		t.Fatal(err)
	}
	r := find(*calls, "POST", "/v10/projects/prj_1/env")
	if r == nil || !strings.Contains(r.query, "upsert=true") || !strings.Contains(r.body, `"target":["production"]`) || r.auth != "Bearer tok" {
		t.Fatalf("push: %+v", r)
	}
}

func TestNetlify(t *testing.T) {
	srv, calls := mock(t, map[string]string{
		"GET /accounts":              `[{"id":"acc1","slug":"me","name":"Me"}]`,
		"GET /sites":                 `[{"id":"s1","name":"blog","account_slug":"me","account_name":"Me"}]`,
		"GET /accounts/acc1/env":     `[{"key":"K","values":[{"value":"all","context":"all"},{"value":"prod","context":"production"}]},{"key":"S","values":[{"value":"","context":"all"}]}]`,
		"PUT /accounts/acc1/env/NEW": ``,
	})
	c := NewNetlify(srv.URL)
	svcs, err := c.Services(ctx, "t")
	if err != nil || len(svcs) != 1 || svcs[0].ID != "acc1|s1" {
		t.Fatalf("%v %+v", err, svcs)
	}
	v, _ := c.GetVars(ctx, "t", svcs[0])
	if len(v) != 1 || v["K"] != "prod" {
		t.Fatalf("vars %v", v)
	}
	if err := c.SetVars(ctx, "t", svcs[0], map[string]string{"NEW": "x"}); err != nil {
		t.Fatal(err)
	}
	if find(*calls, "PUT", "/accounts/acc1/env/NEW") == nil {
		t.Fatal("PUT esperado")
	}
}

func TestHeroku(t *testing.T) {
	srv, calls := mock(t, map[string]string{
		"GET /apps":                  `[{"id":"a1","name":"api","team":{"name":"Acme"}},{"id":"a2","name":"me-app","team":null}]`,
		"GET /apps/a1/config-vars":   `{"A":"1"}`,
		"PATCH /apps/a1/config-vars": `{}`,
	})
	c := NewHeroku(srv.URL)
	svcs, _ := c.Services(ctx, "t")
	if len(svcs) != 2 || svcs[0].Workspace != "Acme" || svcs[1].Workspace != "Pessoal" {
		t.Fatalf("%+v", svcs)
	}
	v, _ := c.GetVars(ctx, "t", svcs[0])
	if v["A"] != "1" {
		t.Fatal(v)
	}
	_ = c.SetVars(ctx, "t", svcs[0], map[string]string{"B": "2"})
	if r := find(*calls, "PATCH", "/apps/a1/config-vars"); r == nil || !strings.Contains(r.body, `"B":"2"`) {
		t.Fatalf("%+v", r)
	}
}

func TestRailway(t *testing.T) {
	srv, calls := mock(t, map[string]string{
		"GQL projects":                 `{"data":{"projects":{"edges":[{"node":{"id":"p1","name":"shop","environments":{"edges":[{"node":{"id":"e1","name":"production"}},{"node":{"id":"e2","name":"staging"}}]},"services":{"edges":[{"node":{"id":"s1","name":"api"}}]}}}]}}}`,
		"GQL variables(projectId":      `{"data":{"variables":{"A":"1"}}}`,
		"GQL variableCollectionUpsert": `{"data":{"variableCollectionUpsert":true}}`,
	})
	c := NewRailway(srv.URL)
	svcs, err := c.Services(ctx, "t")
	if err != nil || len(svcs) != 2 || svcs[0].Env != "api - production" {
		t.Fatalf("%v %+v", err, svcs)
	}
	v, err := c.GetVars(ctx, "t", svcs[0])
	if err != nil || v["A"] != "1" {
		t.Fatalf("%v %v", err, v)
	}
	if err := c.SetVars(ctx, "t", svcs[0], map[string]string{"B": "2"}); err != nil {
		t.Fatal(err)
	}
	last := (*calls)[len(*calls)-1]
	if !strings.Contains(last.body, `"projectId":"p1"`) || !strings.Contains(last.body, `"B":"2"`) {
		t.Fatalf("%s", last.body)
	}
}

func TestDigitalOcean(t *testing.T) {
	app := `{"app":{"id":"app1","spec":{"name":"shop","envs":[{"key":"OLD","value":"o","type":"GENERAL"},{"key":"SEC","value":"EV[1:abc]","type":"SECRET"}],"services":[{"name":"web","envs":[{"key":"W","value":"w"}]}]}}}`
	srv, calls := mock(t, map[string]string{
		"GET /apps":      `{"apps":[{"id":"app1","spec":{"name":"shop","services":[{"name":"web"}]}}]}`,
		"GET /apps/app1": app,
		"PUT /apps/app1": `{}`,
	})
	c := NewDigitalOcean(srv.URL)
	svcs, _ := c.Services(ctx, "t")
	if len(svcs) != 2 {
		t.Fatalf("%+v", svcs)
	}
	v, _ := c.GetVars(ctx, "t", svcs[0])
	if len(v) != 1 || v["OLD"] != "o" {
		t.Fatalf("segredos devem ser ignorados: %v", v)
	}
	w, _ := c.GetVars(ctx, "t", svcs[1])
	if w["W"] != "w" {
		t.Fatalf("%v", w)
	}
	if err := c.SetVars(ctx, "t", svcs[0], map[string]string{"OLD": "new", "ADD": "a"}); err != nil {
		t.Fatal(err)
	}
	r := find(*calls, "PUT", "/apps/app1")
	if r == nil || !strings.Contains(r.body, `"EV[1:abc]"`) || !strings.Contains(r.body, `"new"`) || !strings.Contains(r.body, `"ADD"`) {
		t.Fatalf("%+v", r)
	}
}

func TestCloudflare(t *testing.T) {
	srv, calls := mock(t, map[string]string{
		"GET /accounts":                          `{"success":true,"result":[{"id":"a1","name":"Acme"}]}`,
		"GET /accounts/a1/pages/projects":        `{"success":true,"result":[{"name":"site"}]}`,
		"GET /accounts/a1/pages/projects/site":   `{"success":true,"result":{"deployment_configs":{"production":{"env_vars":{"A":{"type":"plain_text","value":"1"},"S":{"type":"secret_text"}}}}}}`,
		"PATCH /accounts/a1/pages/projects/site": `{"success":true,"result":{}}`,
	})
	c := NewCloudflarePages(srv.URL)
	svcs, _ := c.Services(ctx, "t")
	if len(svcs) != 2 {
		t.Fatalf("%+v", svcs)
	}
	v, _ := c.GetVars(ctx, "t", svcs[0])
	if len(v) != 1 || v["A"] != "1" {
		t.Fatalf("%v", v)
	}
	if err := c.SetVars(ctx, "t", svcs[0], map[string]string{"B": "2"}); err != nil {
		t.Fatal(err)
	}
	if r := find(*calls, "PATCH", "/accounts/a1/pages/projects/site"); r == nil || !strings.Contains(r.body, `"production":{"env_vars":{"B":{"type":"plain_text","value":"2"}}}`) {
		t.Fatalf("%+v", r)
	}
}

func TestFly(t *testing.T) {
	srv, calls := mock(t, map[string]string{
		"GQL apps":       `{"data":{"apps":{"nodes":[{"id":"x","name":"web","organization":{"slug":"me","name":"Me"}}]}}}`,
		"GQL setSecrets": `{"data":{"setSecrets":{"release":{"id":"r"}}}}`,
	})
	c := NewFly(srv.URL)
	svcs, _ := c.Services(ctx, "t")
	if len(svcs) != 1 || svcs[0].ID != "web" {
		t.Fatalf("%+v", svcs)
	}
	if _, err := c.GetVars(ctx, "t", svcs[0]); err != ErrWriteOnly {
		t.Fatal("deveria ser somente escrita")
	}
	if err := c.SetVars(ctx, "t", svcs[0], map[string]string{"K": "v"}); err != nil {
		t.Fatal(err)
	}
	if last := (*calls)[len(*calls)-1]; !strings.Contains(last.body, `"appId":"web"`) || !strings.Contains(last.body, `"replaceAll":false`) {
		t.Fatalf("%s", last.body)
	}
}

func TestGitHubEncrypts(t *testing.T) {
	pub, priv, _ := box.GenerateKey(crand.Reader)
	var got struct{ EncryptedValue, KeyID string }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/user/repos":
			w.Write([]byte(`[{"name":"app","full_name":"me/app","owner":{"login":"me"}}]`))
		case r.URL.Path == "/repos/me/app/actions/secrets/public-key":
			json.NewEncoder(w).Encode(map[string]string{"key_id": "kid", "key": base64.StdEncoding.EncodeToString(pub[:])})
		case r.Method == "PUT" && r.URL.Path == "/repos/me/app/actions/secrets/TOKEN":
			var b map[string]string
			json.NewDecoder(r.Body).Decode(&b)
			got.EncryptedValue, got.KeyID = b["encrypted_value"], b["key_id"]
			w.WriteHeader(201)
		default:
			http.Error(w, "x", 404)
		}
	}))
	defer srv.Close()
	c := NewGitHubActions(srv.URL)
	svcs, err := c.Services(ctx, "t")
	if err != nil || len(svcs) != 1 {
		t.Fatalf("%v %+v", err, svcs)
	}
	if err := c.SetVars(ctx, "t", svcs[0], map[string]string{"TOKEN": "s3cr3t"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(got.EncryptedValue)
	plain, ok := box.OpenAnonymous(nil, raw, pub, priv)
	if !ok || string(plain) != "s3cr3t" || got.KeyID != "kid" {
		t.Fatalf("criptografia incorreta: %q %v", plain, ok)
	}
	if err := c.SetVars(ctx, "t", svcs[0], map[string]string{"GITHUB_X": "1"}); err == nil {
		t.Fatal("prefixo GITHUB_ deveria ser recusado")
	}
}

func TestErrorsDoNotLeakToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "forbidden", 403) }))
	defer srv.Close()
	_, err := NewHeroku(srv.URL).Services(ctx, "SUPERSECRETTOKEN")
	if err == nil || strings.Contains(err.Error(), "SUPERSECRETTOKEN") {
		t.Fatalf("erro vazaria token ou é nulo: %v", err)
	}
}

func TestRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Registry() {
		i := c.Info()
		if i.ID == "" || i.Name == "" || i.TokenURL == "" || seen[i.ID] {
			t.Fatalf("info inválida: %+v", i)
		}
		seen[i.ID] = true
	}
	if len(seen) != 8 {
		t.Fatal(len(seen))
	}
}
