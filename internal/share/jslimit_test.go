package share

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

// A página de Troca segura (docs/share.js) repete o limite do formato cifrado: tem de ser o mesmo da CLI e da API.
func TestPageLimitMatchesGo(t *testing.T) {
	b, err := os.ReadFile("../../docs/share.js")
	if err != nil {
		t.Skip("docs/share.js indisponível:", err)
	}
	m := regexp.MustCompile(`MAX_ARMORED = (\d+);`).FindSubmatch(b)
	if m == nil {
		t.Fatal("docs/share.js sem MAX_ARMORED")
	}
	if n, _ := strconv.Atoi(string(m[1])); n != MaxArmoredSize {
		t.Fatalf("docs/share.js MAX_ARMORED = %d, mas share.MaxArmoredSize = %d: atualize o JS e rode scripts/share-sri.sh", n, MaxArmoredSize)
	}
}
