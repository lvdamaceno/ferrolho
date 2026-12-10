package vault

import "testing"

func TestCategoriesRenameFollowsPasswords(t *testing.T) {
	d := &Data{Projects: map[string]*Project{}}
	if err := d.SetSecret("Senhas", "Gmail", "pw"); err != nil {
		t.Fatal(err)
	}
	cat := "E-mail"
	if err := d.SetMeta("Senhas", "", "Gmail", MetaUpdate{Kind: "login", Category: &cat, Fields: []Field{{Name: "usuário", Value: "eu@x.com"}}}); err != nil {
		t.Fatal(err)
	}
	if d.Projects["Senhas"].Secrets["Gmail"].Category != "E-mail" {
		t.Fatal("category not saved")
	}
	// a meta update without category keeps it
	if err := d.SetMeta("Senhas", "", "Gmail", MetaUpdate{Kind: "login", Favorite: true}); err != nil || d.Projects["Senhas"].Secrets["Gmail"].Category != "E-mail" {
		t.Fatal("nil category must keep the current one")
	}
	list := []Category{{Name: "Correio", Icon: "mail", Color: "#336699"}}
	if err := d.SetCategories(list, map[string]string{"E-mail": "Correio"}); err != nil {
		t.Fatal(err)
	}
	if got := d.Projects["Senhas"].Secrets["Gmail"].Category; got != "Correio" {
		t.Fatalf("rename did not follow: %q", got)
	}
	for _, bad := range [][]Category{{{Name: " "}}, {{Name: "a"}, {Name: "A"}}, {{Name: "a", Color: "red"}}} {
		if err := d.SetCategories(bad, nil); err == nil {
			t.Fatalf("expected error for %+v", bad)
		}
	}
	if len(d.Categories) != 1 {
		t.Fatal("a rejected update must not change the list")
	}
}
