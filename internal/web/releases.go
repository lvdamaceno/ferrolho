package web

import (
	"net/http"
	"regexp"
	"strings"

	ferrolho "github.com/lvdamaceno/ferrolho"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// Release é uma entrada do CHANGELOG.md: versão, data de lançamento e as notas.
type Release struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Notes   []string `json:"notes"`
	NotesEN []string `json:"notes_en"` // tradução (CHANGELOG.en.md); vazio se não houver
}

var (
	relHead  = regexp.MustCompile(`^##\s+(\d+\.\d+\.\d+)(?:\s+\((\d{4}-\d{2}-\d{2})\))?\s*$`)
	semverRe = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	releases = mergeEN(parseChangelog(ferrolho.Changelog), parseChangelog(ferrolho.ChangelogEN))
)

// parseChangelog lê as seções "## X.Y.Z (AAAA-MM-DD)" na ordem do arquivo (a mais
// nova primeiro). Seções sem número de versão (ex.: "Próxima versão") são ignoradas.
// Cada item "- ..." vira uma nota; linhas de continuação são juntas ao item anterior.
func parseChangelog(src string) []Release {
	var out []Release
	var cur *Release
	for _, ln := range strings.Split(src, "\n") {
		if strings.HasPrefix(ln, "## ") {
			if cur != nil {
				out = append(out, *cur)
				cur = nil
			}
			if m := relHead.FindStringSubmatch(strings.TrimRight(ln, " \t\r")); m != nil {
				cur = &Release{Version: m[1], Date: m[2], Notes: []string{}}
			}
			continue
		}
		if cur == nil {
			continue
		}
		t := strings.TrimRight(ln, " \t\r")
		switch {
		case strings.HasPrefix(t, "- "):
			cur.Notes = append(cur.Notes, strings.TrimSpace(t[2:]))
		case strings.TrimSpace(t) != "" && len(cur.Notes) > 0:
			cur.Notes[len(cur.Notes)-1] += " " + strings.TrimSpace(t)
		}
	}
	if cur != nil {
		out = append(out, *cur)
	}
	return out
}

// mergeEN junta as notas em inglês, pela versão, às entradas em português.
func mergeEN(pt, en []Release) []Release {
	by := map[string][]string{}
	for _, r := range en {
		by[r.Version] = r.Notes
	}
	for i := range pt {
		pt[i].NotesEN = by[pt[i].Version]
		if pt[i].NotesEN == nil {
			pt[i].NotesEN = []string{}
		}
	}
	return pt
}

func cleanVersion(v string) string { return strings.TrimPrefix(strings.TrimSpace(v), "v") }

// releasesAPI devolve o histórico e o que mostrar na primeira abertura desta versão.
// "unseen" são as versões lançadas depois da última vista, até a instalada (a mais
// nova primeiro); fica vazio em versão de desenvolvimento ou se já foi vista.
func (s *Server) releasesAPI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	cur := cleanVersion(s.Version)
	var seen string
	_ = v.View(func(d *vault.Data) error { seen = d.Settings.LastSeenVersion; return nil })
	unseen := []Release{}
	if semverRe.MatchString(cur) && seen != cur {
		unseen = betweenSeenAndCurrent(releases, cur, seen)
		if seen == "" && len(unseen) > 1 {
			unseen = unseen[:1] // primeira vez neste cofre: só as notas da versão instalada
		}
	}
	all := releases
	if all == nil {
		all = []Release{}
	}
	writeJSON(w, map[string]any{"current": cur, "seen": seen, "unseen": unseen, "releases": all})
}

// betweenSeenAndCurrent devolve da instalada até a vista (exclusive), no máximo 5, a mais
// nova primeiro. Se a instalada não consta no histórico, ou se a vista é mais nova que ela
// (downgrade), não há nada a mostrar.
func betweenSeenAndCurrent(list []Release, cur, seen string) []Release {
	curIdx, seenIdx := -1, -1
	for i, r := range list {
		if r.Version == cur {
			curIdx = i
		}
		if r.Version == seen {
			seenIdx = i
		}
	}
	if curIdx < 0 || (seenIdx >= 0 && seenIdx < curIdx) {
		return []Release{}
	}
	out := []Release{}
	for _, r := range list[curIdx:] {
		if r.Version == seen || len(out) >= 5 {
			break
		}
		out = append(out, r)
	}
	return out
}

// releasesSeenAPI marca a versão instalada como vista (no cofre, vale para qualquer navegador).
func (s *Server) releasesSeenAPI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Version string }
	if r.Method != "POST" || readJSON(r, &in) != nil || cleanVersion(in.Version) != cleanVersion(s.Version) || !semverRe.MatchString(cleanVersion(in.Version)) {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	ver := cleanVersion(in.Version)
	if err := v.Update(func(d *vault.Data) error { d.Settings.LastSeenVersion = ver; return nil }); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}
