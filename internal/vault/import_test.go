package vault

import (
	"testing"

	"github.com/lvdamaceno/ferrolho/internal/importers"
)

func TestImportItems(t *testing.T) {
	d := newData()
	items := []importers.Item{
		{Folder: "Banco", Name: "Itaú", Kind: "login", Value: "pw1", Fields: []importers.Field{{Name: "usuário", Value: "ana"}}, Favorite: true},
		{Name: "Netflix", Kind: "login", Value: "pw2"},
		{Folder: "Banco", Name: "Itaú", Kind: "login", Value: "pw1"},   // identical: skipped
		{Folder: "Banco", Name: "Itaú", Kind: "login", Value: "outra"}, // clash: suffix
	}
	a, s, err := d.ImportItems(items, "")
	if err != nil || a != 3 || s != 1 {
		t.Fatalf("%d %d %v", a, s, err)
	}
	if x, _ := d.GetSecret("Banco", "Itaú"); x == nil || x.Kind != "login" || !x.Favorite || len(x.Fields) != 1 {
		t.Fatalf("%+v", x)
	}
	if _, err := d.GetSecret("Banco", "Itaú-2"); err != nil {
		t.Fatal("sufixo esperado")
	}
	if _, err := d.GetSecret("Importados", "Netflix"); err != nil {
		t.Fatal("projeto padrão esperado")
	}
}

func login(folder, name, user, url, pw string) importers.Item {
	return importers.Item{Folder: folder, Name: name, Kind: "login", Value: pw,
		Fields: []importers.Field{{Name: "usuário", Value: user}, {Name: "URL", Value: url}}}
}

func TestImportDuplicateModes(t *testing.T) {
	base := func() *Data {
		nd := newData()
		d := &nd
		if _, err := d.ImportWith([]importers.Item{login("", "GitHub", "ana@x.com", "https://www.github.com/login", "velha"), login("", "Dropbox", "ana@x.com", "https://dropbox.com", "dp")}, ImportOptions{DefaultProject: "Senhas"}); err != nil {
			t.Fatal(err)
		}
		return d
	}
	incoming := []importers.Item{
		login("", "github.com", "ANA@x.com", "github.com", "nova"),             // mesma conta, nome e senha diferentes
		login("", "dropbox.com", "ana@x.com", "https://www.dropbox.com", "dp"), // mesma conta e senha: idêntico
		login("", "GitLab", "ana@x.com", "https://gitlab.com", "outra"),        // nova
		login("", "GitHub trabalho", "bia@x.com", "https://github.com", "b"),   // outro usuário: nova
	}
	opt := func(mode string, dry bool) ImportOptions {
		return ImportOptions{DefaultProject: "Senhas", OnDuplicate: mode, DryRun: dry}
	}

	// dry-run não altera o cofre e conta certo
	d := base()
	rep, err := d.ImportWith(incoming, opt(DupKeep, true))
	if err != nil || rep.New != 2 || rep.Identical != 1 || rep.Conflicts != 1 || rep.Added != 1 {
		t.Fatalf("dry-run: %+v %v", rep, err)
	}
	if n := len(d.Projects["Senhas"].Secrets); n != 2 {
		t.Fatalf("dry-run alterou o cofre: %d itens", n)
	}

	// skip: o conflito é ignorado
	d = base()
	if rep, _ = d.ImportWith(incoming, opt(DupSkip, false)); rep.Skipped != 1 || rep.New != 2 || len(d.Projects["Senhas"].Secrets) != 4 {
		t.Fatalf("skip: %+v", rep)
	}
	if d.Projects["Senhas"].Secrets["GitHub"].Value != "velha" {
		t.Fatal("skip não pode mudar a senha")
	}

	// keep: as duas senhas ficam
	d = base()
	if rep, _ = d.ImportWith(incoming, opt(DupKeep, false)); rep.Added != 1 || len(d.Projects["Senhas"].Secrets) != 5 {
		t.Fatalf("keep: %+v", rep)
	}

	// update: a senha do existente é trocada e nenhum item extra aparece
	d = base()
	if rep, _ = d.ImportWith(incoming, opt(DupUpdate, false)); rep.Updated != 1 || len(d.Projects["Senhas"].Secrets) != 4 {
		t.Fatalf("update: %+v", rep)
	}
	if d.Projects["Senhas"].Secrets["GitHub"].Value != "nova" {
		t.Fatal("update deveria trocar a senha")
	}

	if _, err := d.ImportWith(incoming, opt("outro", false)); err == nil {
		t.Fatal("modo inválido deveria falhar")
	}
}

func TestImportRepeatedInsideFile(t *testing.T) {
	d := newData()
	it := login("", "Site", "u", "https://site.com", "pw")
	rep, err := d.ImportWith([]importers.Item{it, it}, ImportOptions{DefaultProject: "Senhas"})
	if err != nil || rep.New != 1 || rep.Identical != 1 {
		t.Fatalf("%+v %v", rep, err)
	}
}

func TestImportUpdateKeepsHistoryAndAsks(t *testing.T) {
	nd := newData()
	d := &nd
	if _, err := d.ImportWith([]importers.Item{login("", "GitHub", "ana@x.com", "https://github.com", "velha")}, ImportOptions{DefaultProject: "Senhas"}); err != nil {
		t.Fatal(err)
	}
	var asked []ImportConflict
	rep, err := d.ImportWith([]importers.Item{login("", "github.com", "ana@x.com", "github.com", "nova")}, ImportOptions{
		DefaultProject: "Senhas",
		Decide:         func(c ImportConflict) string { asked = append(asked, c); return DupUpdate },
	})
	if err != nil || rep.Updated != 1 || len(asked) != 1 {
		t.Fatalf("%+v %v %v", rep, err, asked)
	}
	if c := asked[0]; c.Existing != "GitHub" || c.Site != "github.com" || c.User != "ana@x.com" {
		t.Fatalf("conflito: %+v", c)
	}
	s := d.Projects["Senhas"].Secrets["GitHub"]
	if s.Value != "nova" || len(s.History) != 1 || s.History[0].Value != "velha" {
		t.Fatalf("a senha antiga deveria ir para o histórico: %+v", s)
	}
	// perguntar "pular" mantém a senha atual
	rep, _ = d.ImportWith([]importers.Item{login("", "x", "ana@x.com", "github.com", "terceira")}, ImportOptions{
		DefaultProject: "Senhas", Decide: func(ImportConflict) string { return DupSkip }})
	if rep.Skipped != 1 || d.Projects["Senhas"].Secrets["GitHub"].Value != "nova" {
		t.Fatalf("skip: %+v", rep)
	}
}
