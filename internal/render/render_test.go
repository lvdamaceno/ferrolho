package render

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCompare(t *testing.T) {
	d := Compare(map[string]string{"A": "1", "B": "2", "C": "3"}, map[string]string{"A": "1", "B": "x", "D": "4"})
	if !reflect.DeepEqual(d.Added, []string{"C"}) || !reflect.DeepEqual(d.Changed, []string{"B"}) || !reflect.DeepEqual(d.Removed, []string{"D"}) {
		t.Fatalf("%+v", d)
	}
}

func TestEnvVarsAndPush(t *testing.T) {
	var put []map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(401)
			return
		}
		if r.Method == "PUT" {
			_ = json.NewDecoder(r.Body).Decode(&put)
			w.Write([]byte("[]"))
			return
		}
		w.Write([]byte(`[{"cursor":"c1","envVar":{"key":"A","value":"1"}}]`))
	}))
	defer srv.Close()
	c := New("k")
	c.Base = srv.URL
	vars, err := c.EnvVars(context.Background(), "srv-1")
	if err != nil || vars["A"] != "1" {
		t.Fatalf("%v %v", vars, err)
	}
	if err := c.SetEnvVars(context.Background(), "srv-1", map[string]string{"B": "2"}); err != nil || len(put) != 1 || put[0]["key"] != "B" {
		t.Fatalf("%v %v", put, err)
	}
	if _, err := (&Client{APIKey: "bad", Base: srv.URL, HTTP: http.DefaultClient}).EnvVars(context.Background(), "x"); err == nil {
		t.Fatal("expected 401 error")
	}
}

func TestAnnotate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/projects":
			w.Write([]byte(`[{"cursor":"c","project":{"id":"prj-1","name":"Site"}}]`))
		case "/environments":
			if r.URL.Query().Get("projectId") != "prj-1" {
				w.WriteHeader(400)
				return
			}
			w.Write([]byte(`[{"cursor":"c","environment":{"id":"evm-1","name":"production","projectId":"prj-1"}}]`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	c := New("k")
	c.Base = srv.URL
	svcs := []Service{{ID: "srv-1", EnvironmentID: "evm-1"}, {ID: "srv-2"}}
	if err := c.Annotate(context.Background(), svcs); err != nil {
		t.Fatal(err)
	}
	if svcs[0].ProjectName != "Site" || svcs[0].EnvName != "production" || svcs[1].ProjectName != "" {
		t.Fatalf("%+v", svcs)
	}
}
