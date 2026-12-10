package vault

import "testing"

func wsData(t *testing.T) *Data {
	t.Helper()
	d := &Data{Projects: map[string]*Project{}}
	for name, g := range map[string]string{"a": "Empresa", "b": "Empresa", "c": "Pessoal", "d": ""} {
		p, err := d.EnsureProject(name)
		if err != nil {
			t.Fatal(err)
		}
		p.Group = g
	}
	return d
}

func TestRenameAndMergeWorkspace(t *testing.T) {
	d := wsData(t)
	if n, err := d.RenameWorkspace("Empresa", "ACME"); err != nil || n != 2 {
		t.Fatalf("rename: %d %v", n, err)
	}
	if d.Projects["a"].Group != "ACME" || d.Projects["c"].Group != "Pessoal" {
		t.Fatal("wrong projects relabeled")
	}
	if n, _ := d.RenameWorkspace("ACME", "Pessoal"); n != 2 || d.Projects["a"].Group != "Pessoal" {
		t.Fatal("merge into an existing workspace failed")
	}
	if _, err := d.RenameWorkspace("Nada", "X"); err == nil {
		t.Fatal("renaming a missing workspace must fail")
	}
	if _, err := d.RenameWorkspace("Pessoal", "  "); err == nil {
		t.Fatal("empty new name must fail")
	}
}

func TestUngroupKeepsProjectsEvenWithInferredWorkspace(t *testing.T) {
	d := wsData(t)
	// project "d" has no group but its only environment is linked to a Render workspace
	e, _ := d.EnsureEnv("d", "prod")
	e.RenderWorkspace = "Render Team"
	if d.Projects["d"].Workspace() != "Render Team" {
		t.Fatal("expected the inferred workspace")
	}
	if n, err := d.UngroupWorkspace("Render Team"); err != nil || n != 1 {
		t.Fatalf("ungroup: %d %v", n, err)
	}
	if d.Projects["d"].Workspace() != "" || d.Projects["d"] == nil {
		t.Fatal("project must stay, without workspace")
	}
	if n, _ := d.UngroupWorkspace("Empresa"); n != 2 || len(d.Projects) != 4 {
		t.Fatal("ungroup must not delete projects")
	}
}

func TestDeleteWorkspaceGoesToTrash(t *testing.T) {
	d := wsData(t)
	n, err := d.DeleteWorkspace("Empresa")
	if err != nil || n != 2 {
		t.Fatalf("delete: %d %v", n, err)
	}
	if _, ok := d.Projects["a"]; ok || len(d.Projects) != 2 {
		t.Fatal("only the workspace's projects must go")
	}
	if len(d.Trash) != 2 || d.Trash[0].Kind != "project" {
		t.Fatalf("projects must be restorable from the trash: %+v", d.Trash)
	}
	if _, err := d.DeleteWorkspace(""); err == nil {
		t.Fatal("deleting 'no workspace' must be refused")
	}
}

func TestMoveProject(t *testing.T) {
	d := wsData(t)
	if err := d.MoveProject("d", "Empresa"); err != nil || d.Projects["d"].Workspace() != "Empresa" {
		t.Fatal("move into a workspace failed")
	}
	if err := d.MoveProject("d", ""); err != nil || d.Projects["d"].Workspace() != "" {
		t.Fatal("move out of workspaces failed")
	}
	if err := d.MoveProject("zzz", "X"); err == nil {
		t.Fatal("moving a missing project must fail")
	}
}
