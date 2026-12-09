package connimport

import (
	"path/filepath"
	"testing"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

func TestSlotAndResolve(t *testing.T) {
	info := connector.Info{ID: "vercel", Name: "Vercel"}
	g, p, e := Slot(info, connector.Service{Workspace: "Acme", Project: "site", Env: "production"}, "x")
	if g != "Vercel · Acme" || p != "site" || e != "production" {
		t.Fatalf("%q %q %q", g, p, e)
	}
	g, p, e = Slot(info, connector.Service{Env: "meu app"}, "Pessoal")
	if g != "Vercel · Pessoal" || p != NoProject || e != "meu app" {
		t.Fatalf("%q %q %q", g, p, e)
	}

	fast := vault.KDFParams{Time: 1, MemoryKiB: 8, Threads: 1}
	v, err := vault.Create(filepath.Join(t.TempDir(), "v.db"), "correct horse battery staple", fast)
	if err != nil {
		t.Fatal(err)
	}
	err = v.Update(func(d *vault.Data) error {
		if d.ConnectorEnabled("vercel") {
			t.Error("deveria começar desligado")
		}
		if err := d.SetConnectorAccount("vercel", "Pessoal", "tok123"); err != nil {
			return err
		}
		d.SetConnectorEnabled("vercel", true)
		e, _ := d.EnsureEnv("site", "production")
		e.Link = &vault.Link{Connector: "vercel", ServiceID: "|prj|production", Account: "Pessoal", Name: "site"}
		_ = d.SetVar("site", "production", "A", "1")
		tg, err := Resolve(d, "site", "production")
		if err != nil || tg.Token != "tok123" || tg.Local["A"] != "1" {
			t.Fatalf("resolve: %v %+v", err, tg)
		}
		d.SetConnectorEnabled("vercel", false)
		if _, err := Resolve(d, "site", "production"); err == nil {
			t.Fatal("conector desligado deveria recusar")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
