package vault

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// BackupSettings controls automatic encrypted backups.
type BackupSettings struct {
	Disabled      bool `json:"disabled,omitempty"`
	Keep          int  `json:"keep,omitempty"`           // how many to keep (default 10)
	IntervalHours int  `json:"interval_hours,omitempty"` // minimum time between backups (default 24)
}

func (b BackupSettings) keep() int {
	if b.Keep < 1 {
		return 10
	}
	return b.Keep
}
func (b BackupSettings) interval() time.Duration {
	if b.IntervalHours < 1 {
		return 24 * time.Hour
	}
	return time.Duration(b.IntervalHours) * time.Hour
}

// BackupDir is where automatic backups of the vault at path are kept.
func BackupDir(path string) string { return filepath.Join(filepath.Dir(path), "backups") }

const backupSuffix = ".db.bak"

// backupName builds a backup file name. Each vault keeps its own backups in the
// shared folder, identified by the vault's file name ("vault-<time>.db.bak" for
// vault.db, which is also the legacy format, "pessoal-<time>.db.bak" for pessoal.db).
func backupName(vaultPath string, now time.Time) string {
	return strings.TrimSuffix(filepath.Base(vaultPath), ".db") + "-" + now.Format("20060102-150405") + backupSuffix
}

// isBackupOf reports whether file name n is a backup of the vault at vaultPath.
// The timestamp is matched exactly so that vault "a" never claims backups of "a-b".
func isBackupOf(vaultPath, n string) bool {
	pre := strings.TrimSuffix(filepath.Base(vaultPath), ".db") + "-"
	if !strings.HasPrefix(n, pre) || !strings.HasSuffix(n, backupSuffix) {
		return false
	}
	ts := strings.TrimSuffix(strings.TrimPrefix(n, pre), backupSuffix)
	_, err := time.Parse("20060102-150405", ts)
	return err == nil
}

// OwnsBackup reports whether name (a file in BackupDir) is a backup of the vault at vaultPath.
func OwnsBackup(vaultPath, name string) bool {
	return name == filepath.Base(name) && isBackupOf(vaultPath, name)
}

// ListBackups returns backup files of the vault at path, newest first.
func ListBackups(path string) ([]string, error) {
	ents, err := os.ReadDir(BackupDir(path))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if n := e.Name(); isBackupOf(path, n) {
			out = append(out, filepath.Join(BackupDir(path), n))
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out)))
	return out, nil
}

// BackupIfDue copies the (already encrypted) vault file into the backup folder
// when the newest backup is older than the interval, then prunes old ones.
// It returns the new backup path, or "" when nothing was due or disabled.
func (v *Vault) BackupIfDue(now time.Time) (string, error) {
	v.mu.Lock()
	if v.dek == nil {
		v.mu.Unlock()
		return "", ErrLocked
	}
	cfg := v.data.Settings.Backup
	path := v.path
	v.mu.Unlock()
	if cfg.Disabled {
		return "", nil
	}
	old, err := ListBackups(path)
	if err != nil {
		return "", err
	}
	if len(old) > 0 {
		if fi, err := os.Stat(old[0]); err == nil && now.Sub(fi.ModTime()) < cfg.interval() {
			return "", nil
		}
	}
	return v.backupNow(now, cfg.keep())
}

// BackupNow makes a backup immediately (still pruning to the configured count).
func (v *Vault) BackupNow(now time.Time) (string, error) {
	v.mu.Lock()
	keep := v.data.Settings.Backup.keep()
	locked := v.dek == nil
	v.mu.Unlock()
	if locked {
		return "", ErrLocked
	}
	return v.backupNow(now, keep)
}

func (v *Vault) backupNow(now time.Time, keep int) (string, error) {
	raw, err := os.ReadFile(v.path)
	if err != nil {
		return "", err
	}
	dir := BackupDir(v.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if prev, _ := ListBackups(v.path); len(prev) > 0 { // unchanged since the last backup: nothing to do
		if b, err := os.ReadFile(prev[0]); err == nil && sha256.Sum256(b) == sha256.Sum256(raw) {
			return "", nil
		}
	}
	dst := filepath.Join(dir, backupName(v.path, now))
	if err := os.WriteFile(dst, raw, 0o600); err != nil {
		return "", err
	}
	all, _ := ListBackups(v.path)
	for i := keep; i < len(all); i++ {
		_ = os.Remove(all[i])
	}
	return dst, nil
}

// VerifyBackup opens a backup (or any vault file) with its credentials, proving
// it is intact and decryptable, and returns how many projects it holds.
func VerifyBackup(file, password string, keyFile []byte) (int, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	if !bytes.Contains(raw[:min(len(raw), 64)], []byte("version")) {
		return 0, errors.New("não parece um arquivo de cofre do Ferrolho")
	}
	v, err := OpenWithKeyFile(file, password, keyFile)
	if err != nil {
		return 0, err
	}
	defer v.Lock()
	n := 0
	_ = v.View(func(d *Data) error { n = len(d.Projects); return nil })
	return n, nil
}

// RestoreBackup copies a verified backup over the vault path, keeping the current file aside.
func RestoreBackup(file, vaultPath string) (string, error) {
	cur, err := os.ReadFile(vaultPath)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	aside := ""
	if err == nil {
		aside = fmt.Sprintf("%s.antes-da-restauracao-%s", vaultPath, time.Now().Format("20060102-150405"))
		if err := os.WriteFile(aside, cur, 0o600); err != nil {
			return "", err
		}
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	return aside, os.WriteFile(vaultPath, raw, 0o600)
}
