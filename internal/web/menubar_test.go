package web

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

func TestMenuSummary(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "v.db"), time.Minute)
	if got := s.MenuSummary(); got.Unlocked || s.Unlocked() {
		t.Fatalf("travado: %+v", got)
	}
	v, err := vault.Create(s.Path, "trovao-caneta-9-lagoa-azul", vault.KDFParams{Time: 1, MemoryKiB: 8 * 1024, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	if err := v.Update(func(d *vault.Data) error {
		d.Projects["app"] = &vault.Project{
			Envs:    map[string]*vault.Env{"prod": {Vars: map[string]*vault.Secret{"A": {Value: "1", UpdatedAt: time.Now()}}}},
			Secrets: map[string]*vault.Secret{"site": {Kind: "login", Value: "123", UpdatedAt: time.Now(), ExpiresAt: &past}},
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s.v = v
	idle := time.Now().Add(-30 * time.Second)
	s.lastSeen = idle
	got := s.MenuSummary()
	if !got.Unlocked || got.Projects != 1 || got.Vars != 1 || got.Secrets != 1 || got.Weak != 1 || len(got.Expiring) != 1 {
		t.Fatalf("resumo: %+v", got)
	}
	if !s.lastSeen.Equal(idle) {
		t.Fatal("o resumo não pode contar como atividade")
	}
	s.LockNow()
	if s.Unlocked() || s.MenuSummary().Unlocked {
		t.Fatal("não travou")
	}
}
