package web

import (
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// MenuSummary is what the macOS menu bar shows: counts and item names, never values.
type MenuSummary struct {
	Unlocked                bool
	Projects, Vars, Secrets int
	Weak, Reused, Old       int
	Expiring                []vault.ItemRef // Detail is the expiry date
}

// Unlocked reports whether a vault is open.
func (s *Server) Unlocked() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.v != nil
}

// LockNow locks the vault, like the «Travar» button of the interface.
func (s *Server) LockNow() { s.lock() }

// MenuSummary reads the open vault without counting as activity, so looking at
// the menu never postpones the auto-lock.
func (s *Server) MenuSummary() MenuSummary {
	s.mu.Lock()
	v := s.v
	s.mu.Unlock()
	var out MenuSummary
	if v == nil {
		return out
	}
	err := v.View(func(d *vault.Data) error {
		out.Projects = len(d.Projects)
		for _, p := range d.Projects {
			out.Secrets += len(p.Secrets)
			for _, e := range p.Envs {
				out.Vars += len(e.Vars)
			}
		}
		h := d.Health(time.Now())
		out.Weak, out.Old, out.Expiring = len(h.Weak), len(h.Old), h.Expiring
		for _, g := range h.Reused {
			out.Reused += len(g)
		}
		return nil
	})
	if err != nil { // locked in the meantime
		return MenuSummary{}
	}
	out.Unlocked = true
	return out
}
