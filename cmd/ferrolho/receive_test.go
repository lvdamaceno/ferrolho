package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvdamaceno/ferrolho/internal/share"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := fn()
	w.Close()
	os.Stdout = old
	b, _ := io.ReadAll(r)
	return string(b), err
}

// A observação recebida não pode aparecer na saída padrão; só com --show-note. O valor nunca é impresso.
func TestReceiveHidesNoteByDefault(t *testing.T) {
	dir := t.TempDir()
	v, err := vault.Create(filepath.Join(dir, "vault.db"), "senha-mestra-de-teste-1", vault.KDFParams{Time: 1, MemoryKiB: 64, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	var addr string
	if err := v.Update(func(d *vault.Data) (err error) { addr, err = d.ShareAddress(); return }); err != nil {
		t.Fatal(err)
	}
	const note, value = "FICT-nota-do-remetente-9d2e", "FICT-valor-secreto-41ab"
	seal := func(name string) string {
		text, err := share.Seal(addr, share.Payload{Name: name, Value: value, Note: note})
		if err != nil {
			t.Fatal(err)
		}
		f := filepath.Join(dir, name+".ferrolho")
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	out, err := captureStdout(t, func() error { return cmdReceive(v, []string{seal("A"), "Proj"}) })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, note) || strings.Contains(out, value) {
		t.Fatalf("a saída padrão não pode expor observação nem valor:\n%s", out)
	}
	if !strings.Contains(out, "não exibida") {
		t.Errorf("deveria avisar que há observação: %s", out)
	}
	out, err = captureStdout(t, func() error { return cmdReceive(v, []string{seal("B"), "Proj", "--show-note"}) })
	if err != nil || !strings.Contains(out, note) || strings.Contains(out, value) {
		t.Fatalf("--show-note mostra a observação (e nunca o valor): %v\n%s", err, out)
	}
	// sem observação: nenhuma linha extra
	text, _ := share.Seal(addr, share.Payload{Name: "C", Value: value})
	f := filepath.Join(dir, "C.ferrolho")
	_ = os.WriteFile(f, []byte(text), 0o600)
	if out, err = captureStdout(t, func() error { return cmdReceive(v, []string{f, "Proj"}) }); err != nil || strings.Contains(out, "observação") {
		t.Fatalf("sem observação não deve haver aviso: %v\n%s", err, out)
	}
}
