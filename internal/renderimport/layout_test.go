package renderimport

import (
	"testing"

	"github.com/damacenotech/ferrolho/internal/render"
)

func ks(ws, proj, env, name string) render.KeyedService {
	return render.KeyedService{Service: render.Service{Name: name, OwnerName: ws, ProjectName: proj, EnvName: env}}
}

func TestLayout(t *testing.T) {
	got := Layout([]render.KeyedService{
		ks("Acme", "Integrações Pagamentos", "production", "Preços"),
		ks("Acme", "Site", "production", "api"),
		ks("Acme", "Site", "production", "web"),
		ks("Acme", "", "", "solto (1)"),
		ks("Globex", "Billing", "production", "api"),
		ks("Globex", "Billing", "staging", "api"),
		ks("A", "Mesmo", "production", "x"),
		ks("B", "Mesmo", "production", "y"),
	})
	want := []Slot{
		{"Acme", "Integrações Pagamentos", "Preços"}, {"Acme", "Site", "api"}, {"Acme", "Site", "web"},
		{"Acme", "Sem projeto", "solto -1-"},
		{"Globex", "Billing", "production - api"}, {"Globex", "Billing", "staging - api"},
		{"A", "A - Mesmo", "x"}, {"B", "B - Mesmo", "y"},
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v want %+v", i, got[i], want[i])
		}
	}
}
