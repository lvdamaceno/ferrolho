package vault

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// snapshot guarda o hash e a data de cada arquivo de uma pasta (recursivo), para provar que nada mudou.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	_ = filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return nil
		}
		b, _ := os.ReadFile(p)
		sum := sha256.Sum256(b)
		out[p] = string(sum[:]) + fi.ModTime().String()
		return nil
	})
	return out
}

func sameSnapshot(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func rehearsalVault(t *testing.T, dir string, kf []byte) (*Vault, string, string) {
	t.Helper()
	var v *Vault
	var err error
	if kf != nil {
		v, err = CreateWithKeyFile(filepath.Join(dir, "vault.db"), "correct horse battery staple", kf, fast)
	} else {
		v, err = Create(filepath.Join(dir, "vault.db"), "correct horse battery staple", fast)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Update(func(d *Data) error {
		if err := d.SetVar("loja", "prod", "STRIPE_KEY", "sk_live_valor_secreto"); err != nil {
			return err
		}
		if err := d.SetVar("loja", "prod", "DB_URL", "postgres://u:p@h/db"); err != nil {
			return err
		}
		return d.SetSecret("Senhas", "Banco do Brasil", "senha-do-banco-123")
	}); err != nil {
		t.Fatal(err)
	}
	rec, err := v.CreateRecovery()
	if err != nil {
		t.Fatal(err)
	}
	b, err := v.BackupNow(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return v, b, rec
}

func TestRehearseBackupFindsItemsWithoutExposingValues(t *testing.T) {
	dir := t.TempDir()
	v, backup, _ := rehearsalVault(t, dir, nil)
	defer v.Lock()
	before := snapshot(t, dir)

	r, err := RehearseBackup(backup, RehearsalCreds{Password: "correct horse battery staple"}, "stripe")
	if err != nil {
		t.Fatal(err)
	}
	if r.Projects != 2 || r.Envs != 1 || r.Vars != 2 || r.Secrets != 1 || !r.Searched {
		t.Fatalf("contagens: %+v", r)
	}
	if r.MatchesN != 1 || len(r.Matches) != 1 || r.Matches[0] != (RehearsalMatch{Project: "loja", Env: "prod", Name: "STRIPE_KEY", Kind: "var"}) {
		t.Fatalf("busca: %+v", r.Matches)
	}
	// o projeto também casa (todo o conteúdo dele aparece), e a busca ignora maiúsculas
	if r2, _ := RehearseBackup(backup, RehearsalCreds{Password: "correct horse battery staple"}, "LOJA"); r2.MatchesN != 2 {
		t.Fatalf("busca pelo projeto: %+v", r2)
	}
	if r3, _ := RehearseBackup(backup, RehearsalCreds{Password: "correct horse battery staple"}, "banco"); len(r3.Matches) != 1 || r3.Matches[0].Kind != "secret" {
		t.Fatalf("busca de item: %+v", r3)
	}
	if r4, _ := RehearseBackup(backup, RehearsalCreds{Password: "correct horse battery staple"}, ""); r4.Searched || len(r4.Matches) != 0 || r4.Vars != 2 {
		t.Fatalf("sem busca: %+v", r4)
	}
	// nenhum valor no resultado
	b, _ := json.Marshal(r)
	for _, bad := range []string{"sk_live_valor_secreto", "postgres://", "senha-do-banco-123"} {
		if strings.Contains(string(b), bad) {
			t.Fatalf("o resultado não pode conter valores: %s", b)
		}
	}
	// nada foi gravado em lugar nenhum: backup, cofre e pasta intactos
	if after := snapshot(t, dir); !sameSnapshot(before, after) {
		t.Fatalf("o ensaio alterou arquivos:\nantes: %v\ndepois: %v", before, after)
	}
}

func TestRehearseBackupCredentials(t *testing.T) {
	dir := t.TempDir()
	v, backup, rec := rehearsalVault(t, dir, nil)
	defer v.Lock()
	before := snapshot(t, dir)

	if _, err := RehearseBackup(backup, RehearsalCreds{Password: "senha errada de verdade 1"}, ""); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("senha errada: %v", err)
	}
	// chave de recuperação abre o backup sem a senha
	r, err := RehearseBackup(backup, RehearsalCreds{RecoveryKey: rec}, "stripe")
	if err != nil || r.MatchesN != 1 {
		t.Fatalf("recuperação: %+v %v", r, err)
	}
	if _, err := RehearseBackup(backup, RehearsalCreds{RecoveryKey: strings.Replace(rec, rec[len(rec)-3:], "AAA", 1)}, ""); err == nil {
		t.Fatal("chave de recuperação errada deveria falhar")
	}
	if _, err := RehearseBackup(filepath.Join(dir, "nao-existe.db"), RehearsalCreds{Password: "x"}, ""); err == nil {
		t.Fatal("arquivo inexistente deveria falhar")
	}
	notVault := filepath.Join(dir, "texto.txt")
	_ = os.WriteFile(notVault, []byte("isto não é um cofre"), 0o600)
	if _, err := RehearseBackup(notVault, RehearsalCreds{Password: "x"}, ""); err == nil {
		t.Fatal("arquivo que não é cofre deveria falhar")
	}
	os.Remove(notVault)
	if after := snapshot(t, dir); !sameSnapshot(before, after) {
		t.Fatal("tentativas com falha alteraram arquivos")
	}
}

func TestRehearseBackupKeyFile(t *testing.T) {
	dir := t.TempDir()
	kf, _ := NewKeyFile()
	v, backup, _ := rehearsalVault(t, dir, kf)
	defer v.Lock()

	needs, rec, err := BackupFileInfo(backup)
	if err != nil || !needs || !rec {
		t.Fatalf("o backup exige arquivo-chave e tem recuperação: %v %v %v", needs, rec, err)
	}
	if _, err := RehearseBackup(backup, RehearsalCreds{Password: "correct horse battery staple"}, ""); !errors.Is(err, ErrKeyFile) {
		t.Fatalf("sem arquivo-chave: %v", err)
	}
	if r, err := RehearseBackup(backup, RehearsalCreds{Password: "correct horse battery staple", KeyFile: kf}, "db_"); err != nil || r.MatchesN != 1 {
		t.Fatalf("com arquivo-chave: %+v %v", r, err)
	}
}

func TestRehearseBackupMatchesAreCapped(t *testing.T) {
	dir := t.TempDir()
	v, err := Create(filepath.Join(dir, "vault.db"), "correct horse battery staple", fast)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Lock()
	_ = v.Update(func(d *Data) error {
		for i := 0; i < 120; i++ {
			if err := d.SetVar("p", "e", "VAR_"+string(rune('A'+i%26))+strings.Repeat("x", i/26), "v"); err != nil {
				return err
			}
		}
		return nil
	})
	b, _ := v.BackupNow(time.Now())
	r, err := RehearseBackup(b, RehearsalCreds{Password: "correct horse battery staple"}, "var_")
	if err != nil || r.MatchesN != 120 || len(r.Matches) != maxRehearsalMatches {
		t.Fatalf("limite: total=%d mostrados=%d %v", r.MatchesN, len(r.Matches), err)
	}
	names := []string{}
	for _, m := range r.Matches {
		names = append(names, m.Name)
	}
	if !sort.StringsAreSorted(names) {
		t.Error("os resultados devem vir em ordem alfabética")
	}
}
