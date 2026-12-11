package web

import (
	"os"
	"strings"
	"testing"

	ferrolho "github.com/lvdamaceno/ferrolho"
)

func TestParseChangelog(t *testing.T) {
	src := "# Changelog\n\ntexto\n\n## Próxima versão\n- ainda não\n\n## 1.2.0 (2026-02-03)\n- **Novo**: coisa\n  continua aqui\n- outra\n\n## 1.1.0\n- sem data\n"
	got := parseChangelog(src)
	if len(got) != 2 || got[0].Version != "1.2.0" || got[0].Date != "2026-02-03" || got[1].Version != "1.1.0" || got[1].Date != "" {
		t.Fatalf("%+v", got)
	}
	if len(got[0].Notes) != 2 || got[0].Notes[0] != "**Novo**: coisa continua aqui" {
		t.Fatalf("notas: %+v", got[0].Notes)
	}
}

// O app mostra estas notas: o CHANGELOG precisa ter a versão atual, datada, e todas com data.
func TestChangelogMatchesVersion(t *testing.T) {
	b, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	cur := strings.TrimSpace(string(b))
	found := false
	for _, r := range releases {
		if r.Date == "" {
			t.Errorf("a versão %s está sem data no CHANGELOG.md", r.Version)
		}
		if len(r.Notes) == 0 {
			t.Errorf("a versão %s está sem notas", r.Version)
		}
		if r.Version == cur {
			found = true
		}
	}
	if !found {
		t.Fatalf("CHANGELOG.md não tem a entrada da versão %s", cur)
	}
}

// Toda versão precisa das notas em inglês, com o mesmo número de itens, e o arquivo em inglês
// não pode ter versões que o português não tem.
func TestChangelogEnglishMatches(t *testing.T) {
	pt := map[string]int{}
	for _, r := range releases {
		pt[r.Version] = len(r.Notes)
		if len(r.NotesEN) != len(r.Notes) {
			t.Errorf("versão %s: %d notas em português e %d em inglês", r.Version, len(r.Notes), len(r.NotesEN))
		}
		for _, n := range r.NotesEN {
			if strings.TrimSpace(n) == "" {
				t.Errorf("versão %s: nota em inglês vazia", r.Version)
			}
		}
	}
	for _, r := range parseChangelog(ferrolho.ChangelogEN) {
		if _, ok := pt[r.Version]; !ok {
			t.Errorf("CHANGELOG.en.md tem a versão %s, que não está no CHANGELOG.md", r.Version)
		}
	}
	// as datas precisam ser iguais
	en := map[string]string{}
	for _, r := range parseChangelog(ferrolho.ChangelogEN) {
		en[r.Version] = r.Date
	}
	for _, r := range releases {
		if en[r.Version] != r.Date {
			t.Errorf("versão %s: data %q em português e %q em inglês", r.Version, r.Date, en[r.Version])
		}
	}
}

func TestBetweenSeenAndCurrent(t *testing.T) {
	l := []Release{{Version: "0.6.0"}, {Version: "0.5.1"}, {Version: "0.5.0"}, {Version: "0.4.0"}}
	vs := func(rs []Release) string {
		var o []string
		for _, r := range rs {
			o = append(o, r.Version)
		}
		return strings.Join(o, ",")
	}
	cases := []struct{ cur, seen, want string }{
		{"0.6.0", "0.5.0", "0.6.0,0.5.1"},             // atualizou pulando uma
		{"0.6.0", "0.5.1", "0.6.0"},                   // atualização simples
		{"0.5.0", "0.6.0", ""},                        // downgrade: nada a mostrar
		{"0.9.9", "0.5.0", ""},                        // versão que não consta no histórico
		{"0.6.0", "0.1.0", "0.6.0,0.5.1,0.5.0,0.4.0"}, // vista que não consta: até o fim
	}
	for _, c := range cases {
		if got := vs(betweenSeenAndCurrent(l, c.cur, c.seen)); got != c.want {
			t.Errorf("cur=%s seen=%s: %q, queria %q", c.cur, c.seen, got, c.want)
		}
	}
}

func TestReleasesAPI(t *testing.T) {
	ts := newTestSrv(t)
	const local = "http://127.0.0.1:47821"
	ts.s.Version = "v" + releases[0].Version
	rr, _ := ts.do("/api/setup", local, "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"})
	cookie := rr.Result().Cookies()[0]

	_, out := ts.do("/api/releases", local, "", cookie, map[string]any{})
	un, _ := out["unseen"].([]any)
	if len(un) != 1 || out["current"] != releases[0].Version || len(out["releases"].([]any)) != len(releases) {
		t.Fatalf("primeira abertura: %v", out)
	}
	if rr, _ := ts.do("/api/releases/seen", local, "", cookie, map[string]any{"Version": "9.9.9"}); rr.Code != 400 {
		t.Fatalf("versão diferente da instalada deve ser recusada: %d", rr.Code)
	}
	if rr, _ := ts.do("/api/releases/seen", local, "", cookie, map[string]any{"Version": ts.s.Version}); rr.Code != 200 {
		t.Fatalf("marcar vista: %d", rr.Code)
	}
	_, out = ts.do("/api/releases", local, "", cookie, map[string]any{})
	if un, _ := out["unseen"].([]any); len(un) != 0 || out["seen"] != releases[0].Version {
		t.Fatalf("depois de vista não deve reaparecer: %v", out)
	}
	// versão de desenvolvimento nunca mostra o resumo, mas o histórico existe
	ts.s.Version = "dev"
	_, out = ts.do("/api/releases", local, "", cookie, map[string]any{})
	if un, _ := out["unseen"].([]any); len(un) != 0 || len(out["releases"].([]any)) == 0 {
		t.Fatalf("dev: %v", out)
	}
}
