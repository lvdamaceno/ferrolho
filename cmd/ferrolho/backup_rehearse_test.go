package main

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// run captura o que o comando imprime e alimenta o stdin (senha/chave) sem terminal.
func runRehearse(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	old, oldIn := os.Stdout, stdinReader
	r, w, _ := os.Pipe()
	os.Stdout = w
	stdinReader = bufio.NewReader(strings.NewReader(stdin))
	err := cmdBackupRehearse(args)
	w.Close()
	os.Stdout, stdinReader = old, oldIn
	b, _ := io.ReadAll(r)
	return string(b), err
}

func TestBackupRehearseCLI(t *testing.T) {
	dir := t.TempDir()
	v, err := vault.Create(filepath.Join(dir, "vault.db"), "senha-mestra-de-teste-1", vault.KDFParams{Time: 1, MemoryKiB: 64, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Update(func(d *vault.Data) error { return d.SetVar("loja", "prod", "STRIPE_KEY", "sk_live_valor_secreto") }); err != nil {
		t.Fatal(err)
	}
	rec, _ := v.CreateRecovery()
	bk, err := v.BackupNow(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(v.Path())

	out, err := runRehearse(t, "senha-mestra-de-teste-1\n", bk, "stripe")
	if err != nil || !strings.Contains(out, "1 projetos") || !strings.Contains(out, "STRIPE_KEY") || !strings.Contains(out, "Nada foi escrito") {
		t.Fatalf("senha: %v\n%s", err, out)
	}
	if strings.Contains(out, "sk_live_valor_secreto") {
		t.Fatal("a saída não pode conter valores")
	}
	if out, err = runRehearse(t, rec+"\n", bk, "--recovery"); err != nil || !strings.Contains(out, "1 projetos") {
		t.Fatalf("recuperação: %v\n%s", err, out)
	}
	if _, err = runRehearse(t, "senha-errada\n", bk); err == nil {
		t.Fatal("senha errada deveria falhar")
	}
	if _, err = runRehearse(t, "", filepath.Join(dir, "nao-existe.db")); err == nil {
		t.Fatal("arquivo inexistente deveria falhar")
	}
	if _, err = runRehearse(t, ""); err == nil {
		t.Fatal("sem arquivo deveria falhar")
	}
	if after, _ := os.ReadFile(v.Path()); string(after) != string(before) {
		t.Fatal("o cofre ativo não pode mudar")
	}
}
