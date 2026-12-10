package vault

import (
	"errors"
	"fmt"
	"strings"
)

const maxWorkspaceName = 100

// Workspace is the workspace a project shows under: its Group, or, for data
// imported before groups existed, the single Render workspace of its environments.
func (p *Project) Workspace() string {
	if p.Group != "" {
		return p.Group
	}
	if p.Ungrouped {
		return ""
	}
	ws := ""
	for _, e := range p.Envs {
		if e.RenderWorkspace == "" || (ws != "" && ws != e.RenderWorkspace) {
			return ""
		}
		ws = e.RenderWorkspace
	}
	return ws
}

func cleanWorkspace(name string) (string, error) {
	name = strings.TrimSpace(name)
	if len([]rune(name)) > maxWorkspaceName {
		return "", fmt.Errorf("nome do workspace muito longo (máximo %d caracteres)", maxWorkspaceName)
	}
	return name, nil
}

// projectsIn lists the projects shown under workspace ws ("" = no workspace).
func (d *Data) projectsIn(ws string) []string {
	var out []string
	for _, n := range SortedKeys(d.Projects) {
		if d.Projects[n].Workspace() == ws {
			out = append(out, n)
		}
	}
	return out
}

// MoveProject puts a project under another workspace ("" removes it from any).
func (d *Data) MoveProject(project, ws string) error {
	p, err := d.Project(project)
	if err != nil {
		return err
	}
	if ws, err = cleanWorkspace(ws); err != nil {
		return err
	}
	p.Group, p.Ungrouped = ws, ws == ""
	d.addAudit("project.move", project+" → "+ws)
	return nil
}

// RenameWorkspace relabels every project of a workspace. If the new name already
// exists, the two workspaces become one. It returns how many projects changed.
func (d *Data) RenameWorkspace(from, to string) (int, error) {
	to, err := cleanWorkspace(to)
	if err != nil {
		return 0, err
	}
	if from == "" || to == "" {
		return 0, errors.New("informe o workspace e o novo nome")
	}
	names := d.projectsIn(from)
	if len(names) == 0 {
		return 0, fmt.Errorf("workspace %q não existe", from)
	}
	for _, n := range names {
		d.Projects[n].Group = to
	}
	d.addAudit("workspace.rename", from+" → "+to)
	return len(names), nil
}

// UngroupWorkspace dissolves a workspace: its projects stay, without a workspace.
func (d *Data) UngroupWorkspace(name string) (int, error) {
	names := d.projectsIn(name)
	if name == "" || len(names) == 0 {
		return 0, fmt.Errorf("workspace %q não existe", name)
	}
	for _, n := range names {
		d.Projects[n].Group, d.Projects[n].Ungrouped = "", true
	}
	d.addAudit("workspace.ungroup", name)
	return len(names), nil
}

// DeleteWorkspace deletes every project of a workspace. Each one goes to the
// trash, so it can be restored for 30 days.
func (d *Data) DeleteWorkspace(name string) (int, error) {
	names := d.projectsIn(name)
	if name == "" || len(names) == 0 {
		return 0, fmt.Errorf("workspace %q não existe", name)
	}
	for _, n := range names {
		if err := d.DeleteEnv(n, ""); err != nil {
			return 0, err
		}
	}
	d.addAudit("workspace.delete", fmt.Sprintf("%s (%d projetos)", name, len(names)))
	return len(names), nil
}
