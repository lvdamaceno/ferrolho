package vault

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Two vaults in the same folder must keep separate backups: one vault's backup
// must neither postpone, rotate out nor appear in the other's list.
func TestBackupsAreSeparatePerVault(t *testing.T) {
	dir := t.TempDir()
	a, err := Create(dir+"/vault.db", "correct horse battery staple", fast)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Create(dir+"/pessoal.db", "another long passphrase here 42", fast)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	_ = a.Update(func(d *Data) error { return d.SetVar("p", "e", "K", "1") })
	_ = b.Update(func(d *Data) error { return d.SetVar("p", "e", "K", "2") })
	if p, err := a.BackupIfDue(now); err != nil || p == "" {
		t.Fatalf("backup do vault: %q %v", p, err)
	}
	// the other vault is still due even though a backup was just made in the same folder
	if p, err := b.BackupIfDue(now); err != nil || p == "" {
		t.Fatalf("backup do pessoal deveria ser feito: %q %v", p, err)
	}
	la, _ := ListBackups(dir + "/vault.db")
	lb, _ := ListBackups(dir + "/pessoal.db")
	if len(la) != 1 || len(lb) != 1 || !strings.Contains(la[0], "vault-") || !strings.Contains(lb[0], "pessoal-") {
		t.Fatalf("listas misturadas: %v %v", la, lb)
	}
	// rotation of one must not touch the other
	_ = a.Update(func(d *Data) error { d.Settings.Backup = BackupSettings{Keep: 1}; return nil })
	for i := 1; i <= 3; i++ {
		_ = a.Update(func(d *Data) error { return d.SetVar("p", "e", "K", fmt.Sprint("x", i)) })
		_, _ = a.BackupNow(now.Add(time.Duration(i) * time.Minute))
	}
	if la, _ = ListBackups(dir + "/vault.db"); len(la) != 1 {
		t.Fatalf("rotação do vault: %d", len(la))
	}
	if lb, _ = ListBackups(dir + "/pessoal.db"); len(lb) != 1 {
		t.Fatalf("rotação do vault apagou backup do pessoal: %d", len(lb))
	}
	if OwnsBackup(dir+"/vault.db", lb[0][strings.LastIndex(lb[0], "/")+1:]) {
		t.Fatal("vault não deve reivindicar backup do pessoal")
	}
}

func TestBackupNameDoesNotClaimSimilarVault(t *testing.T) {
	if isBackupOf("/x/vault.db", "vault-old-20260101-120000.db.bak") {
		t.Fatal("vault.db não deve reivindicar backups de vault-old.db")
	}
	if !isBackupOf("/x/vault.db", "vault-20260101-120000.db.bak") {
		t.Fatal("formato legado deve continuar valendo")
	}
}
