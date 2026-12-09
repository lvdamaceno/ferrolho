package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

var fast = KDFParams{Time: 1, MemoryKiB: 64, Threads: 1}

func TestRoundTripAndWrongPassword(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	v, err := Create(path, "correct horse", fast)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Update(func(d *Data) error { return d.SetVar("api", "prod", "DB_URL", "postgres://secret") }); err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if err := v.View(func(*Data) error { return nil }); err != ErrLocked {
		t.Fatalf("expected ErrLocked, got %v", err)
	}
	if _, err := Open(path, "wrong password"); err != ErrWrongPassword {
		t.Fatalf("expected ErrWrongPassword, got %v", err)
	}
	v2, err := Open(path, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	_ = v2.View(func(d *Data) error {
		s, err := d.GetVar("api", "prod", "DB_URL")
		if err != nil || s.Value != "postgres://secret" {
			t.Fatalf("bad value: %v %v", s, err)
		}
		return nil
	})
}

func TestNoPlaintextOnDiskAndPerms(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	v, _ := Create(path, "correct horse", fast)
	_ = v.Update(func(d *Data) error { return d.SetVar("meuprojeto", "prod", "TOKEN", "super-secret-value") })
	raw, _ := os.ReadFile(path)
	for _, needle := range []string{"super-secret-value", "meuprojeto", "TOKEN"} {
		if bytes.Contains(raw, []byte(needle)) {
			t.Fatalf("plaintext %q found on disk", needle)
		}
	}
	st, _ := os.Stat(path)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %v", st.Mode().Perm())
	}
}

func TestTamperDetected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	_, _ = Create(path, "correct horse", fast)
	raw, _ := os.ReadFile(path)
	// flip a byte inside the base64 data field
	i := bytes.Index(raw, []byte(`"data":"`)) + 12
	raw[i] ^= 1
	_ = os.WriteFile(path, raw, 0o600)
	if _, err := Open(path, "correct horse"); err == nil {
		t.Fatal("tampering not detected")
	}
}

func TestChangePasswordAndHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	v, _ := Create(path, "correct horse", fast)
	_ = v.Update(func(d *Data) error { return d.SetVar("a", "b", "K", "1") })
	_ = v.Update(func(d *Data) error { return d.SetVar("a", "b", "K", "2") })
	if err := v.ChangePassword("new password!", fast); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path, "correct horse"); err == nil {
		t.Fatal("old password still works")
	}
	v2, err := Open(path, "new password!")
	if err != nil {
		t.Fatal(err)
	}
	_ = v2.View(func(d *Data) error {
		s, _ := d.GetVar("a", "b", "K")
		if s.Value != "2" || len(s.History) != 1 || s.History[0].Value != "1" {
			t.Fatalf("history wrong: %+v", s)
		}
		return nil
	})
}

func TestUpdateRollbackOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	v, _ := Create(path, "correct horse", fast)
	if err := v.Update(func(d *Data) error { return d.SetVar("a", "b", "bad key!", "x") }); err == nil {
		t.Fatal("expected invalid key error")
	}
	_ = v.View(func(d *Data) error {
		if len(d.Projects) != 0 {
			t.Fatalf("rollback failed: %v", d.Projects)
		}
		return nil
	})
}

func TestDotenvRoundTrip(t *testing.T) {
	in := map[string]string{"A": "1", "B": "has space", "C": "multi\nline", "D": `q"uote`, "E": ""}
	out, err := ParseDotenv(FormatDotenv(in))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range in {
		if out[k] != v {
			t.Errorf("%s: got %q want %q", k, out[k], v)
		}
	}
}

func TestRenderKeysAndLegacyMigration(t *testing.T) {
	d := newData()
	d.Settings.RenderAPIKey = "legacy"
	d.normalize()
	if len(d.Settings.RenderKeys) != 1 || d.Settings.RenderKeys[0].Label != "default" || d.Settings.RenderAPIKey != "" {
		t.Fatalf("migration failed: %+v", d.Settings)
	}
	if err := d.SetRenderKey("Empresa A", "k1"); err != nil {
		t.Fatal(err)
	}
	if k, _ := d.RenderKeyFor("Empresa A"); k != "k1" {
		t.Fatal("wrong key")
	}
	if _, err := d.RenderKeyFor("nope"); err == nil {
		t.Fatal("expected error for unknown label")
	}
	if err := d.DeleteRenderKey("Empresa A"); err != nil {
		t.Fatal(err)
	}
}

func TestAccentedNames(t *testing.T) {
	d := newData()
	if err := d.SetVar("Integrações Pagamentos", "Preços", "API_KEY", "x"); err != nil {
		t.Fatal(err)
	}
	if err := d.SetVar("bad/name", "prod", "K", "x"); err == nil {
		t.Fatal("slash must stay invalid in project names")
	}
}
