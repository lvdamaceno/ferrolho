package web

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

type egressView struct {
	Services []struct {
		ID       string   `json:"id"`
		Host     string   `json:"host"`
		Enabled  bool     `json:"enabled"`
		Accounts []string `json:"accounts"`
	} `json:"services"`
	Extensions []map[string]any `json:"extensions"`
	Remote     bool             `json:"remote"`
	LAN        struct {
		Enabled bool `json:"enabled"`
	} `json:"lan"`
	Log []struct {
		Service   string `json:"service"`
		Action    string `json:"action"`
		Initiator string `json:"initiator"`
		OK        bool   `json:"ok"`
	} `json:"log"`
	LogTotal int `json:"log_total"`
}

func (o *opened) egress() (egressView, string) {
	o.t.Helper()
	rr, _ := o.call("GET", "/api/egress", nil)
	if rr.Code != 200 {
		o.t.Fatalf("/api/egress: %d %s", rr.Code, rr.Body)
	}
	var v egressView
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		o.t.Fatal(err)
	}
	return v, rr.Body.String()
}

// last devolve "serviço/ação/ok" da entrada mais recente (o log vem do mais novo para o mais antigo).
func (v egressView) last(i int) string {
	if i >= len(v.Log) {
		return "<nada>"
	}
	e := v.Log[i]
	ok := "falhou"
	if e.OK {
		ok = "ok"
	}
	return e.Service + "/" + e.Action + "/" + ok + "/" + e.Initiator
}

func TestEgressLogCoversExternalOperations(t *testing.T) {
	f := &hostingFake{renderEV: map[string]string{"A": "1"}, vercelEV: []map[string]any{{"key": "A", "value": "1", "target": []string{"production"}}}}
	useHostingFake(t, f)
	o := newOpened(t)

	if v, _ := o.egress(); len(v.Log) != 0 || v.LogTotal != 0 {
		t.Fatalf("cofre novo não tem saídas: %+v", v.Log)
	}

	// recusado antes de sair: nada registrado
	o.call("GET", "/api/connectors/services?id=vercel", nil) // sem token (502 sem rede)
	o.call("GET", "/api/render/services", nil)               // sem key (400)
	o.call("POST", "/api/connectors/push", map[string]any{}) // sem confirmar (400)
	o.call("POST", "/api/health/breach", map[string]any{})   // sem logins: nada a consultar
	if v, _ := o.egress(); len(v.Log) != 0 {
		t.Fatalf("pedidos que não saíram foram registrados: %+v", v.Log)
	}

	// Render
	o.mustOK("POST", "/api/render/key", map[string]any{"Label": "acme", "Key": "rnd_segredo"})
	o.call("GET", "/api/render/services", nil)
	if v, _ := o.egress(); v.last(0) != "render/list/ok/user" {
		t.Fatalf("render list: %v", v.last(0))
	}

	// Vercel (conector)
	o.mustOK("POST", "/api/connectors/account", map[string]any{"ID": "vercel", "Label": "pessoal", "Token": "vtok_segredo"})
	o.call("GET", "/api/connectors/services?id=vercel", nil)
	o.mustOK("POST", "/api/connectors/link", map[string]any{"Project": "loja", "Env": "prod", "ID": "vercel", "ServiceID": "|p1|production", "Account": "pessoal", "Name": "loja"})
	o.mustOK("POST", "/api/var", map[string]any{"Project": "loja", "Env": "prod", "Key": "A", "Value": "local"})
	o.call("GET", "/api/connectors/diff?project=loja&env=prod", nil)
	o.mustOK("POST", "/api/connectors/pull", map[string]any{"Project": "loja", "Env": "prod"})
	o.mustOK("POST", "/api/connectors/push", map[string]any{"Project": "loja", "Env": "prod", "Confirm": true})
	o.call("POST", "/api/connectors/import-all", map[string]any{"ID": "vercel", "on_conflict": "update"})
	f.fail = true
	o.call("POST", "/api/connectors/push", map[string]any{"Project": "loja", "Env": "prod", "Confirm": true})
	f.fail = false

	// verificação de versão (o servidor falso não tem a rota: 502, registrado como falha)
	o.call("POST", "/api/update-check", map[string]any{})

	v, raw := o.egress()
	want := []string{"github-update/check/falhou/user", "vercel/push/falhou/user", "vercel/import/ok/user", "vercel/push/ok/user", "vercel/pull/ok/user", "vercel/diff/ok/user", "vercel/list/ok/user", "render/list/ok/user"}
	if v.LogTotal != len(want) {
		t.Fatalf("total %d, esperado %d: %+v", v.LogTotal, len(want), v.Log)
	}
	for i, w := range want {
		if got := v.last(i); got != w {
			t.Errorf("log[%d] = %s, esperado %s", i, got, w)
		}
	}
	// nada sensível no painel
	for _, bad := range []string{"vtok_segredo", "rnd_segredo", "local", "token_hash", "http://", "https://"} {
		if strings.Contains(raw, bad) {
			t.Errorf("o painel não pode conter %q", bad)
		}
	}
	// conectores ligados e contas
	got := map[string]bool{}
	for _, s := range v.Services {
		if s.Enabled && len(s.Accounts) > 0 {
			got[s.ID] = true
		}
	}
	if !got["render"] || !got["vercel"] || got["netlify"] {
		t.Errorf("conectores ligados = %v", got)
	}
	// os primeiros da lista são os ligados
	if !v.Services[0].Enabled {
		t.Error("ligados devem vir primeiro")
	}
}

func TestEgressLogIsCappedAndFixedFields(t *testing.T) {
	o := newOpened(t)
	if err := o.s.v.Update(func(d *vault.Data) error {
		for i := 0; i < 700; i++ {
			d.LogEgress("render", "pull", "user", true)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	v, _ := o.egress()
	if v.LogTotal != 500 || len(v.Log) != 100 {
		t.Fatalf("limite do registro: total=%d mostrados=%d", v.LogTotal, len(v.Log))
	}
}

func TestEgressRoutesLocalOnly(t *testing.T) {
	ts, _ := lanSrv(t)
	ck := pairDevice(t, ts)
	sess := openVault(t, ts, "senha-mestra-longa-123")
	if rr := ts.lanReqFrom("192.168.1.50:1", "GET", "/api/egress", nil, ck, sess); rr.Code != 403 {
		t.Fatalf("o painel não existe para o celular: %d", rr.Code)
	}
}

func TestEgressCatalogCoversConnectors(t *testing.T) {
	for _, c := range connector.Registry() {
		id := c.Info().ID
		if connectorHosts[id] == "" {
			t.Errorf("conector %q sem host no catálogo de saídas (web/egress.go)", id)
		}
		if !egressKnown(id) {
			t.Errorf("conector %q fora do catálogo", id)
		}
	}
	for _, id := range []string{egHIBP, egUpdate, egRender, egConnector} {
		if !egressKnown(id) {
			t.Errorf("%q deveria ser conhecido", id)
		}
	}
	if egressKnown("qualquer-coisa") {
		t.Error("serviço desconhecido não pode entrar no registro")
	}
}
