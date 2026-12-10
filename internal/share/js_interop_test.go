package share

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The fixture is produced by the browser implementation (docs/share.js); this
// keeps the Go and JS formats in lockstep.
func TestOpensBrowserFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/js_fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct{ Address, Secret, Sealed, Name, Value, Note string }
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	sk, err := b32.DecodeString(strings.ToUpper(strings.TrimPrefix(f.Secret, "ferrolhosk1")))
	if err != nil || len(sk) != 34 {
		t.Fatal("bad secret key in fixture", err)
	}
	priv := sk[:32]
	if a, _ := Address(priv); a != f.Address {
		t.Fatalf("address mismatch: %s vs %s", a, f.Address)
	}
	p, err := Open(priv, f.Sealed)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != f.Name || p.Value != f.Value || p.Note != f.Note {
		t.Fatalf("payload mismatch: %+v", p)
	}
}
