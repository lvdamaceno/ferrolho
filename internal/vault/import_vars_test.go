package vault

import "testing"

func TestImportVar(t *testing.T) {
	nd := newData()
	d := &nd
	imp := func(val string, o VarImportOptions) string {
		r, err := d.ImportVar("api", "prod", "DB_URL", val, o)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := imp("v1", VarImportOptions{}); r != VarNew {
		t.Fatalf("novo: %s", r)
	}
	if r := imp("v1", VarImportOptions{}); r != VarSame {
		t.Fatalf("igual: %s", r)
	}
	// padrão: nunca sobrescreve em silêncio
	if r := imp("v2", VarImportOptions{}); r != VarKept || d.Projects["api"].Envs["prod"].Vars["DB_URL"].Value != "v1" {
		t.Fatalf("keep: %s", r)
	}
	// a pergunta decide por conflito e recebe só nomes
	var asked []VarConflict
	ask := VarImportOptions{Decide: func(c VarConflict) string { asked = append(asked, c); return VarUpdate }}
	if r := imp("v2", ask); r != VarUpdated || len(asked) != 1 || asked[0] != (VarConflict{"api", "prod", "DB_URL"}) {
		t.Fatalf("decide: %s %v", r, asked)
	}
	s := d.Projects["api"].Envs["prod"].Vars["DB_URL"]
	if s.Value != "v2" || len(s.History) != 1 || s.History[0].Value != "v1" {
		t.Fatalf("o valor antigo deve ir para o histórico: %+v", s)
	}
	if r := imp("v3", VarImportOptions{OnConflict: VarUpdate}); r != VarUpdated {
		t.Fatalf("update: %s", r)
	}
	if _, err := d.ImportVar("api", "prod", "DB_URL", "v4", VarImportOptions{OnConflict: "x"}); err == nil {
		t.Fatal("modo inválido deveria falhar")
	}
}
