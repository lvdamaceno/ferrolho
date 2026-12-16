package main

import (
	"bufio"
	"errors"
	"fmt"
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

func setupReceive(t *testing.T) (*vault.Vault, string, func(name, value string) string) {
	t.Helper()
	dir := t.TempDir()
	v, err := vault.Create(filepath.Join(dir, "vault.db"), "senha-mestra-de-teste-1", vault.KDFParams{Time: 1, MemoryKiB: 64, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	var addr string
	if err := v.Update(func(d *vault.Data) (err error) { addr, err = d.ShareAddress(); return }); err != nil {
		t.Fatal(err)
	}
	n := 0
	return v, dir, func(name, value string) string {
		n++
		text, err := share.Seal(addr, share.Payload{Name: name, Value: value})
		if err != nil {
			t.Fatal(err)
		}
		f := filepath.Join(dir, fmt.Sprintf("m%d.ferrolho", n))
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
}

func secretValue(v *vault.Vault, project, name string) string {
	var val string
	_ = v.View(func(d *vault.Data) error {
		if s, err := d.GetSecret(project, name); err == nil {
			val = s.Value
		}
		return nil
	})
	return val
}

// Sem terminal (scripts, CI): mostra nome e destino, avisa que a autoria não é verificada, e colisão é erro,
// a menos que --name (renomear) ou --overwrite (autorizar) seja informado.
func TestReceiveCollisionNonInteractive(t *testing.T) {
	receiveInteractive = func() bool { return false }
	defer func() { receiveInteractive = func() bool { return false } }()
	v, _, mk := setupReceive(t)
	if err := cmdReceive(v, []string{mk("TOKEN", "FICT-v1"), "Proj"}); err != nil {
		t.Fatal(err)
	}
	f2 := mk("TOKEN", "FICT-v2")
	err := cmdReceive(v, []string{f2, "Proj"})
	if !errors.Is(err, vault.ErrReceiveCollision) || secretValue(v, "Proj", "TOKEN") != "FICT-v1" {
		t.Fatalf("colisão sem autorização deve falhar sem gravar: %v / %q", err, secretValue(v, "Proj", "TOKEN"))
	}
	if err := cmdReceive(v, []string{f2, "Proj", "--name", "TOKEN2"}); err != nil || secretValue(v, "Proj", "TOKEN2") != "FICT-v2" || secretValue(v, "Proj", "TOKEN") != "FICT-v1" {
		t.Fatalf("--name deve gravar com outro nome: %v", err)
	}
	if err := cmdReceive(v, []string{mk("TOKEN", "FICT-v3"), "Proj", "--overwrite"}); err != nil || secretValue(v, "Proj", "TOKEN") != "FICT-v3" {
		t.Fatalf("--overwrite deve substituir: %v", err)
	}
}

// Com terminal: pergunta antes de gravar; cancelar não grava; renomear e substituir funcionam.
func TestReceiveInteractive(t *testing.T) {
	receiveInteractive = func() bool { return true }
	defer func() { receiveInteractive = func() bool { return false } }()
	ask := func(input string, fn func() error) error {
		old := stdinReader
		stdinReader = bufio.NewReader(strings.NewReader(input))
		defer func() { stdinReader = old }()
		return fn()
	}
	v, _, mk := setupReceive(t)
	f1 := mk("TOKEN", "FICT-v1")
	if err := ask("n\n", func() error { return cmdReceive(v, []string{f1, "Proj"}) }); err == nil || secretValue(v, "Proj", "TOKEN") != "" {
		t.Fatalf("responder não deve cancelar sem gravar: %v", err)
	}
	if err := ask("s\n", func() error { return cmdReceive(v, []string{f1, "Proj"}) }); err != nil || secretValue(v, "Proj", "TOKEN") != "FICT-v1" {
		t.Fatalf("confirmar deve gravar: %v", err)
	}
	f2 := mk("TOKEN", "FICT-v2")
	if err := ask("\n", func() error { return cmdReceive(v, []string{f2, "Proj"}) }); err == nil || secretValue(v, "Proj", "TOKEN") != "FICT-v1" {
		t.Fatalf("colisão: o padrão é cancelar: %v", err)
	}
	if err := ask("r\nNOVO\ns\n", func() error { return cmdReceive(v, []string{f2, "Proj"}) }); err != nil || secretValue(v, "Proj", "NOVO") != "FICT-v2" || secretValue(v, "Proj", "TOKEN") != "FICT-v1" {
		t.Fatalf("renomear deve gravar com o novo nome: %v", err)
	}
	if err := ask("s\n", func() error { return cmdReceive(v, []string{mk("TOKEN", "FICT-v3"), "Proj"}) }); err != nil || secretValue(v, "Proj", "TOKEN") != "FICT-v3" {
		t.Fatalf("substituir deve gravar: %v", err)
	}
}
