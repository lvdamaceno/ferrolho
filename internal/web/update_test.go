package web

import "testing"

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
