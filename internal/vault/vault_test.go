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
	v, err := Create(path, "correct horse battery staple", fast)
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
	v2, err := Open(path, "correct horse battery staple")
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
	v, _ := Create(path, "correct horse battery staple", fast)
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
	_, _ = Create(path, "correct horse battery staple", fast)
	raw, _ := os.ReadFile(path)
	// flip a byte inside the base64 data field
	i := bytes.Index(raw, []byte(`"data":"`)) + 12
	raw[i] ^= 1
	_ = os.WriteFile(path, raw, 0o600)
	if _, err := Open(path, "correct horse battery staple"); err == nil {
		t.Fatal("tampering not detected")
	}
}

func TestChangePasswordAndHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	v, _ := Create(path, "correct horse battery staple", fast)
	_ = v.Update(func(d *Data) error { return d.SetVar("a", "b", "K", "1") })
	_ = v.Update(func(d *Data) error { return d.SetVar("a", "b", "K", "2") })
	if err := v.ChangePassword("another long passphrase 42!", fast); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path, "correct horse battery staple"); err == nil {
		t.Fatal("old password still works")
	}
	v2, err := Open(path, "another long passphrase 42!")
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
	v, _ := Create(path, "correct horse battery staple", fast)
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

func TestCheckPassword(t *testing.T) {
	bad := []string{"short1A!", "aaaaaaaaaaaa", "123456789012", "abcdefghijkl", "password1234", "Password12345!", "alllowercaseon", "senha1234567"}
	for _, p := range bad {
		if CheckPassword(p) == nil {
			t.Errorf("deveria recusar %q", p)
		}
	}
	good := []string{"cavalo-nuvem-ferro-tigela-sol", "correct horse battery staple", "Xk9#mQ2$vL7!", "frase com acentuação é ótima"}
	for _, p := range good {
		if err := CheckPassword(p); err != nil {
			t.Errorf("deveria aceitar %q: %v", p, err)
		}
	}
}

func TestKeyFileAndRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	kf, _ := NewKeyFile()
	v, err := CreateWithKeyFile(path, "correct horse battery staple", kf, fast)
	if err != nil {
		t.Fatal(err)
	}
	_ = v.Update(func(d *Data) error { return d.SetVar("p", "e", "K", "secret-value") })
	rk, err := v.CreateRecovery()
	if err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if need, _ := NeedsKeyFile(path); !need {
		t.Fatal("deveria exigir arquivo-chave")
	}
	if _, err := Open(path, "correct horse battery staple"); err != ErrKeyFile {
		t.Fatalf("sem arquivo-chave: %v", err)
	}
	other, _ := NewKeyFile()
	if _, err := OpenWithKeyFile(path, "correct horse battery staple", other); err != ErrWrongPassword {
		t.Fatalf("arquivo-chave errado: %v", err)
	}
	v2, err := OpenWithKeyFile(path, "correct horse battery staple", kf)
	if err != nil {
		t.Fatal(err)
	}
	v2.Lock()
	// lost everything: recover with the recovery key, set a new password, drop the key file
	v3, err := OpenWithRecovery(path, rk)
	if err != nil {
		t.Fatal(err)
	}
	if err := v3.SetKeyFile("a brand new long passphrase 9", nil); err != nil {
		t.Fatal(err)
	}
	v3.Lock()
	v4, err := Open(path, "a brand new long passphrase 9")
	if err != nil {
		t.Fatal(err)
	}
	_ = v4.View(func(d *Data) error {
		if s, err := d.GetVar("p", "e", "K"); err != nil || s.Value != "secret-value" {
			t.Fatalf("dados perdidos: %v", err)
		}
		return nil
	})
	if _, err := OpenWithRecovery(path, rk); err != nil {
		t.Fatalf("recuperação deveria seguir válida após trocar a senha: %v", err)
	}
	if _, err := OpenWithRecovery(path, "FRK1-AAAAAA-AAAAAA"); err == nil {
		t.Fatal("chave inválida aceita")
	}
	v4.Lock()
}

func TestRecoverySplit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	v, _ := Create(path, "correct horse battery staple", fast)
	rk, _ := v.CreateRecovery()
	shares, err := SplitRecovery(rk, 5, 3)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CombineRecovery([]string{shares[4], shares[0], shares[2]})
	if err != nil || got != rk {
		t.Fatalf("combine: %v %q vs %q", err, got, rk)
	}
	if bad, _ := CombineRecovery(shares[:2]); bad == rk {
		t.Fatal("2 partes não deveriam bastar")
	}
	if _, err := CombineRecovery([]string{shares[0], "FRP1-3-XXXX"}); err == nil {
		t.Fatal("parte inválida aceita")
	}
	if err := v.RemoveRecovery(); err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if _, err := OpenWithRecovery(path, rk); err != ErrNoRecovery {
		t.Fatalf("revogada: %v", err)
	}
}

func TestValidateKDFLimits(t *testing.T) {
	ok := []KDFParams{DefaultKDF, {Time: 1, MemoryKiB: 8, Threads: 1}, {Time: MaxKDFTime, MemoryKiB: MaxKDFMemoryKiB, Threads: MaxKDFThreads}}
	for _, p := range ok {
		if err := ValidateKDF(p); err != nil {
			t.Fatalf("%+v deveria ser aceito: %v", p, err)
		}
	}
	bad := []KDFParams{{0, 64, 1}, {1, 7, 1}, {1, 64, 0}, {MaxKDFTime + 1, 64, 1}, {1, MaxKDFMemoryKiB + 1, 1}, {1, 64, MaxKDFThreads + 1}}
	for _, p := range bad {
		if err := ValidateKDF(p); err == nil {
			t.Fatalf("%+v deveria ser rejeitado", p)
		}
	}
}

func TestOpenRejectsHugeKDF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.fer")
	if _, err := Create(path, "correct horse battery staple", fast); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	raw = bytes.Replace(raw, []byte(`"time":1`), []byte(`"time":4000000`), 1)
	os.WriteFile(path, raw, 0600)
	if _, err := Open(path, "correct horse battery staple"); err == nil {
		t.Fatal("deveria rejeitar tempo gigante sem derivar")
	}
}
