package web

import (
	"strings"
	"testing"
)

func TestBackupRehearsalAPI(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/var", map[string]any{"Project": "loja", "Env": "prod", "Key": "STRIPE_KEY", "Value": "sk_live_segredo_enorme"})
	rec, err := o.s.v.CreateRecovery()
	if err != nil {
		t.Fatal(err)
	}
	_, now := o.call("POST", "/api/backups", map[string]any{"Action": "now"})
	file, _ := now["file"].(string)
	if file == "" {
		t.Fatalf("backup: %v", now)
	}

	// o que o backup exige
	if rr, in := o.call("POST", "/api/backups", map[string]any{"Action": "inspect", "Name": file}); rr.Code != 200 || in["keyfile"] != false || in["recovery"] != true {
		t.Fatalf("inspect: %d %s", rr.Code, rr.Body)
	}

	// ensaio com a senha e uma busca
	rr, res := o.call("POST", "/api/backups", map[string]any{"Action": "rehearse", "Name": file, "Password": testPW, "Query": "stripe"})
	if rr.Code != 200 || res["matches_total"] != float64(1) || res["searched"] != true {
		t.Fatalf("rehearse: %d %s", rr.Code, rr.Body)
	}
	ms, _ := res["matches"].([]any)
	if m := ms[0].(map[string]any); m["name"] != "STRIPE_KEY" || m["project"] != "loja" || m["env"] != "prod" {
		t.Fatalf("achado: %v", m)
	}
	if strings.Contains(rr.Body.String(), "sk_live_segredo_enorme") {
		t.Fatal("o ensaio não pode devolver valores")
	}

	// com a chave de recuperação, sem senha
	if rr, res = o.call("POST", "/api/backups", map[string]any{"Action": "rehearse", "Name": file, "Recovery": rec, "Query": "stripe"}); rr.Code != 200 || res["matches_total"] != float64(1) {
		t.Fatalf("rehearse com recuperação: %d %s", rr.Code, rr.Body)
	}

	// recusas
	for name, body := range map[string]map[string]any{
		"senha errada":       {"Action": "rehearse", "Name": file, "Password": "errada-errada-errada-1!"},
		"recuperação errada": {"Action": "rehearse", "Name": file, "Recovery": "lixo"},
		"nome fora da pasta": {"Action": "rehearse", "Name": "../vault.db", "Password": testPW},
		"nome inexistente":   {"Action": "rehearse", "Name": "vault-19990101-000000.db", "Password": testPW},
		"inspect inválido":   {"Action": "inspect", "Name": "../vault.db"},
	} {
		if rr, _ := o.call("POST", "/api/backups", body); rr.Code != 400 {
			t.Errorf("%s: %d, esperado 400", name, rr.Code)
		}
	}
	// a verificação antiga continua funcionando
	if rr, _ := o.call("POST", "/api/backups", map[string]any{"Action": "verify", "Name": file, "Password": testPW}); rr.Code != 200 {
		t.Errorf("verify: %d", rr.Code)
	}
}
