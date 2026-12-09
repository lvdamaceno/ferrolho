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
