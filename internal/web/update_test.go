package web

import (
	"strings"
	"testing"
)

func TestVersionCompare(t *testing.T) {
	cases := []struct {
		cur, lat string
		outdated bool
	}{{"v0.2.0", "v0.2.1", true}, {"0.2.0", "v0.2.0", false}, {"v0.2.0-3-gabc", "v0.2.0", false}, {"v0.1.9", "v0.2.0", true}, {"v1.0.0", "v0.9.9", false}}
	for _, c := range cases {
		cu, _ := parseVersion(c.cur)
		la, _ := parseVersion(c.lat)
		if newer(la, cu) != c.outdated {
			t.Errorf("%s vs %s", c.cur, c.lat)
		}
	}
	if _, ok := parseVersion("5560f8c"); ok {
		t.Error("commit hash should not parse")
	}
}

func TestUpdateDownloadHelpers(t *testing.T) {
	if assetNameFor("darwin", "arm64") != "Ferrolho-macos.zip" || assetNameFor("windows", "arm64") != "ferrolho-windows-arm64.zip" ||
		assetNameFor("linux", "amd64") != "ferrolho-linux-amd64.tar.gz" || assetNameFor("plan9", "x") != "" {
		t.Fatal("nome do pacote")
	}
	h := strings.Repeat("ab", 32)
	if got := parseSums("zzz  outro.zip\n"+h+"  Ferrolho-macos.zip\n", "Ferrolho-macos.zip"); got != h {
		t.Fatalf("hash: %q", got)
	}
	if parseSums("curto  Ferrolho-macos.zip\n", "Ferrolho-macos.zip") != "" || parseSums(h+"  x\n", "y") != "" {
		t.Fatal("hash inválido ou arquivo ausente deve dar vazio")
	}
	if !safeAssetURL(releaseDownloadPrefix+"v0.6.0/x.zip") || safeAssetURL("https://evil.example/ferrolho/releases/download/x") || safeAssetURL("http://github.com/lvdamaceno/ferrolho/releases/download/x") {
		t.Fatal("url permitida")
	}
}
