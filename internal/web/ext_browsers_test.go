package web

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// pairBrowser pareia uma extensão (origem e nome) e devolve o token dela.
func pairBrowser(t *testing.T, o *opened, origin, name string) string {
	t.Helper()
	if rr, _ := o.call("POST", "/api/ext/code", map[string]any{}); rr.Code != 200 {
		t.Fatalf("gerar código: %d %s", rr.Code, rr.Body)
	}
	o.s.mu.Lock()
	code := o.s.ext.code
	o.s.mu.Unlock()
	rr, out := o.ts().do("/ext/pair", origin, "", nil, map[string]any{"Code": code, "Name": name})
	tok, _ := out["token"].(string)
	if rr.Code != 200 || tok == "" {
		t.Fatalf("parear %s: %d %s", origin, rr.Code, rr.Body)
	}
	return tok
}

func (o *opened) ts() *testSrv { return o.testSrv }

type extRow struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Kind    string    `json:"kind"`
	LastUse time.Time `json:"last_use"`
	Created time.Time `json:"created_at"`
}

func extRows(t *testing.T, o *opened) []extRow {
	t.Helper()
	rr, _ := o.call("GET", "/api/ext/list", nil)
	var rows []extRow
	if err := json.Unmarshal(rr.Body.Bytes(), &rows); err != nil {
		t.Fatalf("lista: %v %s", err, rr.Body)
	}
	return rows
}

func rowByName(rows []extRow, name string) *extRow {
	for i := range rows {
		if rows[i].Name == name {
			return &rows[i]
		}
	}
	return nil
}

func TestTwoPairedBrowsersAreIdentifiedAndRevokedIndividually(t *testing.T) {
	o := newOpened(t)
	const (
		chromeA = "chrome-extension://aaaaaaaaaaaaaaaa"
		chromeB = "chrome-extension://bbbbbbbbbbbbbbbb"
		fox     = "moz-extension://cccccccc-0000-0000-0000-000000000000"
	)
	tokA := pairBrowser(t, o, chromeA, "Chrome")
	tokB := pairBrowser(t, o, chromeB, "Chrome") // mesmo nome do outro
	tokF := pairBrowser(t, o, fox, "Firefox")

	// identificação: nomes distintos, tipo de navegador e «ainda sem uso»
	rows := extRows(t, o)
	if len(rows) != 3 || rowByName(rows, "Chrome") == nil || rowByName(rows, "Chrome (2)") == nil || rowByName(rows, "Firefox") == nil {
		t.Fatalf("nomes: %+v", rows)
	}
	if rowByName(rows, "Firefox").Kind != "firefox" || rowByName(rows, "Chrome").Kind != "chromium" {
		t.Errorf("tipo do navegador: %+v", rows)
	}
	for _, r := range rows {
		if !r.LastUse.IsZero() {
			t.Errorf("%s ainda não foi usado, mas last_use = %v", r.Name, r.LastUse)
		}
	}

	// só o navegador que consultou ganha horário de último uso
	if rr, _ := o.ts().do("/ext/logins", chromeA, tokA, nil, map[string]any{"URL": "https://instagram.com"}); rr.Code != 200 {
		t.Fatalf("A consulta: %d", rr.Code)
	}
	rows = extRows(t, o)
	if a := rowByName(rows, "Chrome"); a.LastUse.IsZero() || time.Since(a.LastUse) > time.Minute {
		t.Errorf("A deveria ter último uso recente: %+v", a)
	}
	if !rowByName(rows, "Chrome (2)").LastUse.IsZero() || !rowByName(rows, "Firefox").LastUse.IsZero() {
		t.Error("B e Firefox não foram usados")
	}
	// o horário também foi gravado no cofre (sobrevive a reiniciar o app)
	persisted := false
	_ = o.s.v.View(func(d *vault.Data) error {
		for _, e := range d.Settings.Extensions {
			if e.Origin == chromeA && !e.LastUse.IsZero() {
				persisted = true
			}
		}
		return nil
	})
	if !persisted {
		t.Error("o último uso deveria estar gravado no cofre")
	}
	// ...mas uma segunda consulta na mesma hora não regrava o cofre
	before, _ := os.Stat(o.s.Path)
	o.ts().do("/ext/logins", chromeA, tokA, nil, map[string]any{"URL": "https://instagram.com"})
	after, _ := os.Stat(o.s.Path)
	if !after.ModTime().Equal(before.ModTime()) {
		t.Error("consultas seguidas não devem regravar o cofre a cada uso")
	}

	// renomear
	bID := rowByName(rows, "Chrome (2)").ID
	if rr, _ := o.call("POST", "/api/ext/rename", map[string]any{"ID": bID, "Name": "  Chrome do trabalho  "}); rr.Code != 200 {
		t.Fatalf("renomear: %d %s", rr.Code, rr.Body)
	}
	rows = extRows(t, o)
	if rowByName(rows, "Chrome do trabalho") == nil {
		t.Fatalf("nome novo: %+v", rows)
	}
	// nome já usado por outro ganha sufixo; nome vazio, grande ou id desconhecido são recusados
	o.call("POST", "/api/ext/rename", map[string]any{"ID": bID, "Name": "firefox"})
	if rowByName(extRows(t, o), "firefox (2)") == nil {
		t.Errorf("nome repetido deveria ganhar sufixo: %+v", extRows(t, o))
	}
	for name, body := range map[string]map[string]any{
		"vazio":        {"ID": bID, "Name": "   "},
		"grande":       {"ID": bID, "Name": strings.Repeat("x", 61)},
		"desconhecido": {"ID": "nao-existe", "Name": "x"},
	} {
		if rr, _ := o.call("POST", "/api/ext/rename", body); rr.Code != 400 {
			t.Errorf("renomear %s: %d, esperado 400", name, rr.Code)
		}
	}

	// revogar o A: ele é rejeitado, os outros dois continuam funcionando
	aID := rowByName(extRows(t, o), "Chrome").ID
	if rr, _ := o.call("POST", "/api/ext/revoke", map[string]any{"ID": aID}); rr.Code != 200 {
		t.Fatalf("revogar: %d", rr.Code)
	}
	if rr, _ := o.ts().do("/ext/logins", chromeA, tokA, nil, map[string]any{"URL": "https://instagram.com"}); rr.Code != 401 {
		t.Errorf("A revogado deveria dar 401, deu %d", rr.Code)
	}
	if rr, _ := o.ts().do("/ext/status", chromeA, tokA, nil, map[string]any{}); !strings.Contains(rr.Body.String(), `"paired":false`) {
		t.Errorf("status do A revogado: %s", rr.Body)
	}
	for name, c := range map[string][2]string{"B": {chromeB, tokB}, "Firefox": {fox, tokF}} {
		if rr, _ := o.ts().do("/ext/logins", c[0], c[1], nil, map[string]any{"URL": "https://instagram.com"}); rr.Code != 200 {
			t.Errorf("%s deveria continuar pareado: %d", name, rr.Code)
		}
	}
	if rows = extRows(t, o); len(rows) != 2 {
		t.Errorf("depois de revogar sobram 2: %+v", rows)
	}
	// o token do A não serve na origem do B
	if rr, _ := o.ts().do("/ext/logins", chromeB, tokA, nil, map[string]any{"URL": "https://instagram.com"}); rr.Code != 401 {
		t.Errorf("token do A na origem do B: %d", rr.Code)
	}
	// a auditoria guarda quem foi renomeado e revogado, sem tokens
	rr, _ := o.call("GET", "/api/audit", nil)
	for _, w := range []string{"ext.rename", "ext.revoke", "ext.pair"} {
		if !strings.Contains(rr.Body.String(), w) {
			t.Errorf("auditoria sem %s", w)
		}
	}
	for _, bad := range []string{tokA, tokB, tokF} {
		if strings.Contains(rr.Body.String(), bad) {
			t.Fatal("token na auditoria")
		}
	}
}
