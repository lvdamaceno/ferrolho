// Package renderimport brings Render services (grouped like the Render dashboard) into the vault.
package renderimport

import (
	"regexp"
	"strings"

	"github.com/damacenotech/ferrolho/internal/render"
)

var badNameChars = regexp.MustCompile(`[^\p{L}\p{N}._ -]+`)

// SafeName turns arbitrary text into a valid Ferrolho project/env name.
func SafeName(s string) string {
	s = strings.TrimLeft(badNameChars.ReplaceAllString(s, "-"), " ._-")
	if r := []rune(s); len(r) > 64 {
		s = strings.TrimRight(string(r[:64]), " ._-")
	}
	if s == "" {
		return "servico"
	}
	return s
}

// NoProject is the project that holds services which are not inside a Render project.
const NoProject = "Sem projeto"

// Slot says where a service lives in the vault: Group (Render workspace) > Project > Env (service).
type Slot struct{ Group, Project, Env string }

// Layout mirrors the Render dashboard: workspace -> project -> service.
//   - The workspace is the parent folder (Project.Group).
//   - Services outside any Render project go to a project named "Sem projeto".
//   - Project names are unique in the vault: when the same project name exists in
//     two workspaces, it is prefixed with "Workspace - ".
//   - When a Render project has several environments (production/staging...), the
//     service name is prefixed with the environment: "production - api".
func Layout(svcs []render.KeyedService) []Slot {
	base := make([]string, len(svcs))
	isProj := make([]bool, len(svcs))
	workspaces := map[string]map[string]bool{}
	for i, s := range svcs {
		base[i] = NoProject
		if s.ProjectName != "" {
			base[i], isProj[i] = s.ProjectName, true
		}
		if workspaces[base[i]] == nil {
			workspaces[base[i]] = map[string]bool{}
		}
		workspaces[base[i]][s.OwnerName] = true
	}
	proj := make([]string, len(svcs))
	envsPerProject := map[string]map[string]bool{}
	for i, s := range svcs {
		proj[i] = base[i]
		if len(workspaces[base[i]]) > 1 {
			proj[i] = s.OwnerName + " - " + base[i]
		}
		if isProj[i] {
			if envsPerProject[proj[i]] == nil {
				envsPerProject[proj[i]] = map[string]bool{}
			}
			envsPerProject[proj[i]][s.EnvName] = true
		}
	}
	out := make([]Slot, len(svcs))
	for i, s := range svcs {
		env := s.Name
		if isProj[i] && len(envsPerProject[proj[i]]) > 1 {
			env = s.EnvName + " - " + s.Name
		}
		out[i] = Slot{Group: s.OwnerName, Project: SafeName(proj[i]), Env: SafeName(env)}
	}
	return out
}
