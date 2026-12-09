package vault

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"time"
	"unicode/utf8"
)

// ItemRef points at an item without exposing its value.
type ItemRef struct {
	Project string `json:"project"`
	Env     string `json:"env,omitempty"`
	Name    string `json:"name"`
	Kind    string `json:"kind,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// Health is a password/secret hygiene report (names and reasons only, never values).
type Health struct {
	Total    int         `json:"total"`
	Weak     []ItemRef   `json:"weak"`
	Reused   [][]ItemRef `json:"reused"`
	Old      []ItemRef   `json:"old"`
	Expiring []ItemRef   `json:"expiring"`
}

func weakValue(v string) bool {
	if utf8.RuneCountInString(v) < 8 {
		return true
	}
	uniq := map[rune]bool{}
	for _, c := range v {
		uniq[c] = true
	}
	return len(uniq) < 5 || isSequence([]rune(v))
}

// Health analyses every item. Logins are checked for weak/reused passwords;
// every item can be old (past its rotation period) or expiring.
func (d *Data) Health(now time.Time) Health {
	h := Health{Weak: []ItemRef{}, Reused: [][]ItemRef{}, Old: []ItemRef{}, Expiring: []ItemRef{}}
	byHash := map[string][]ItemRef{}
	visit := func(project, env, name string, s *Secret) {
		h.Total++
		ref := ItemRef{Project: project, Env: env, Name: name, Kind: s.Kind}
		if s.Kind == "login" && s.Value != "" {
			if weakValue(s.Value) {
				h.Weak = append(h.Weak, ref)
			}
			sum := sha256.Sum256([]byte(s.Value))
			k := hex.EncodeToString(sum[:])
			byHash[k] = append(byHash[k], ref)
		}
		age := int(now.Sub(s.UpdatedAt).Hours() / 24)
		limit := s.RotateDays
		if limit == 0 && s.Kind == "login" {
			limit = 365
		}
		if limit > 0 && age >= limit {
			r := ref
			r.Detail = itoaDays(age)
			h.Old = append(h.Old, r)
		}
		if s.ExpiresAt != nil && s.ExpiresAt.Before(now.Add(14*24*time.Hour)) {
			r := ref
			r.Detail = s.ExpiresAt.Format("2006-01-02")
			h.Expiring = append(h.Expiring, r)
		}
	}
	for _, pn := range SortedKeys(d.Projects) {
		p := d.Projects[pn]
		for _, en := range SortedKeys(p.Envs) {
			for _, k := range SortedKeys(p.Envs[en].Vars) {
				visit(pn, en, k, p.Envs[en].Vars[k])
			}
		}
		for _, k := range SortedKeys(p.Secrets) {
			visit(pn, "", k, p.Secrets[k])
		}
	}
	for _, refs := range byHash {
		if len(refs) > 1 {
			h.Reused = append(h.Reused, refs)
		}
	}
	sort.Slice(h.Reused, func(i, j int) bool { return h.Reused[i][0].Name < h.Reused[j][0].Name })
	return h
}

func itoaDays(n int) string {
	s := ""
	if n == 0 {
		return "0"
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
