package winhello

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Cada embrulho usa um nonce novo: o mesmo segredo e a mesma senha nunca geram o mesmo arquivo.
func TestWrapIsRandomized(t *testing.T) {
	secret := []byte("segredo-do-hello")
	a, err := wrap(secret, "senha")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := wrap(secret, "senha")
	if bytes.Equal(a, b) {
		t.Error("dois embrulhos idênticos: o nonce não está sendo sorteado")
	}
	if bytes.Contains(a, []byte("senha")) {
		t.Error("a senha aparece em claro no arquivo")
	}
}

// O blob não pode ser aberto com um segredo vazio nem de um cofre para outro (o segredo muda por cofre).
func TestUnwrapRejectsOtherSecrets(t *testing.T) {
	blob, _ := wrap([]byte("segredo-A"), "senha")
	for _, s := range [][]byte{nil, {}, []byte("segredo-B"), []byte("segredo-a")} {
		if _, err := unwrap(s, blob); err == nil {
			t.Errorf("o segredo %q abriu o blob", s)
		}
	}
	if _, err := unwrap([]byte("segredo-A"), nil); err == nil {
		t.Error("blob vazio deveria falhar")
	}
}

func TestBlobPathBesideVault(t *testing.T) {
	if got := blobPath("/x/y/v.db"); got != "/x/y/v.db.hello" {
		t.Errorf("blobPath = %q", got)
	}
}

// Fora do Windows nada funciona e nada é gravado.
func TestUnsupportedPlatformDoesNothing(t *testing.T) {
	if Supported() {
		t.Skip("só vale onde o Hello não existe")
	}
	p := filepath.Join(t.TempDir(), "v.db")
	if err := Enable(p, "senha"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Enable: %v", err)
	}
	if _, err := Get(p); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Get: %v", err)
	}
	if Enabled(p) {
		t.Error("Enabled deveria ser falso")
	}
	if _, err := os.Stat(blobPath(p)); err == nil {
		t.Error("Enable criou um arquivo mesmo sem suporte")
	}
	// Enabled continua falso mesmo que sobre um .hello de outra máquina
	_ = os.WriteFile(blobPath(p), []byte("x"), 0o600)
	if Enabled(p) {
		t.Error("Enabled deveria ser falso fora do Windows")
	}
	Disable(p)
	if _, err := os.Stat(blobPath(p)); err == nil {
		t.Error("Disable deveria apagar o arquivo do Hello")
	}
}
