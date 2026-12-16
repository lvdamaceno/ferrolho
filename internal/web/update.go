package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const latestReleaseURL = "https://api.github.com/repos/lvdamaceno/ferrolho/releases/latest"

// parseVersion extracts major.minor.patch from strings like "v0.2.0" or
// "v0.2.0-3-gabc123" (a build ahead of the tag). ok is false for unparseable
// values such as a bare commit hash.
func parseVersion(s string) (v [3]int, ok bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func newer(latest, current [3]int) bool {
	for i := range latest {
		if latest[i] != current[i] {
			return latest[i] > current[i]
		}
	}
	return false
}

// updateCheck asks GitHub for the latest release. It only runs when the user
// clicks the version tag: Ferrolho never contacts the network on its own.
func (s *Server) updateCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	markEgress(r, egUpdate)
	req, _ := http.NewRequestWithContext(r.Context(), "GET", latestReleaseURL, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ferrolho")
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		jsonErr(w, 502, "sem conexão com o GitHub")
		return
	}
	defer resp.Body.Close()
	var rel struct {
		Tag string `json:"tag_name"`
		URL string `json:"html_url"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(http.MaxBytesReader(w, resp.Body, 1<<20)).Decode(&rel) != nil || rel.Tag == "" {
		jsonErr(w, 502, fmt.Sprintf("resposta inesperada do GitHub (%d)", resp.StatusCode))
		return
	}
	cur, okCur := parseVersion(s.Version)
	lat, okLat := parseVersion(rel.Tag)
	writeJSON(w, map[string]any{"current": s.Version, "latest": rel.Tag, "url": "https://github.com/lvdamaceno/ferrolho/releases/latest",
		"known": okCur && okLat, "outdated": okCur && okLat && newer(lat, cur)})
}
