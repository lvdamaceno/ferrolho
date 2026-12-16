package web

import (
	"strings"
	"testing"
	"time"
)

func TestBackupCodesAPIFlow(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/secret", map[string]any{"Project": "Senhas", "Name": "GitHub", "Value": "senha-do-github"})
	const list = "1. AAAA-1111\n2. BBBB-2222\n3. CCCC-3333\n"
	rr, imp := o.call("POST", "/api/codes", map[string]any{"Action": "import", "Project": "Senhas", "Name": "GitHub", "Text": list})
	if rr.Code != 200 || imp["added"] != float64(3) {
		t.Fatalf("importar: %d %s", rr.Code, rr.Body)
	}

	// só a contagem aparece na árvore e na revelação do item
	rr, _ = o.call("GET", "/api/tree", nil)
	if !strings.Contains(rr.Body.String(), `"codes_left":3`) {
		t.Errorf("árvore sem a contagem: %s", rr.Body)
	}
	for _, p := range []string{"/api/tree", "/api/reveal?project=Senhas&key=GitHub", "/api/audit", "/api/codes?project=Senhas&name=GitHub"} {
		rr, _ = o.call("GET", p, nil)
		for _, bad := range []string{"AAAA-1111", "BBBB-2222", "CCCC-3333"} {
			if strings.Contains(rr.Body.String(), bad) {
				t.Errorf("%s não pode conter códigos: %s", p, rr.Body)
			}
		}
	}
	if _, rev := o.call("GET", "/api/reveal?project=Senhas&key=GitHub", nil); rev["codes_left"] != float64(3) || rev["backup_codes"] != nil {
		t.Errorf("reveal: %v", rev)
	}

	// revelar um por vez; revelar de novo não consome
	_, n1 := o.call("POST", "/api/codes", map[string]any{"Action": "next", "Project": "Senhas", "Name": "GitHub"})
	_, n1b := o.call("POST", "/api/codes", map[string]any{"Action": "next", "Project": "Senhas", "Name": "GitHub"})
	if n1["code"] != "AAAA-1111" || n1b["id"] != n1["id"] || n1["left"] != float64(3) {
		t.Fatalf("next: %v / %v", n1, n1b)
	}
	// marcar como usado é explícito; o próximo muda e a contagem cai
	if rr, _ := o.call("POST", "/api/codes", map[string]any{"Action": "use", "Project": "Senhas", "Name": "GitHub", "ID": n1["id"]}); rr.Code != 200 {
		t.Fatalf("use: %d", rr.Code)
	}
	if _, n2 := o.call("POST", "/api/codes", map[string]any{"Action": "next", "Project": "Senhas", "Name": "GitHub"}); n2["code"] != "BBBB-2222" || n2["left"] != float64(2) {
		t.Fatalf("depois de usar: %v", n2)
	}
	_, st := o.call("GET", "/api/codes?project=Senhas&name=GitHub", nil)
	used, _ := st["used"].([]any)
	if st["left"] != float64(2) || st["total"] != float64(3) || len(used) != 1 {
		t.Fatalf("estado: %v", st)
	}
	// desfazer
	o.mustOK("POST", "/api/codes", map[string]any{"Action": "undo", "Project": "Senhas", "Name": "GitHub", "ID": n1["id"]})
	if _, n3 := o.call("POST", "/api/codes", map[string]any{"Action": "next", "Project": "Senhas", "Name": "GitHub"}); n3["code"] != "AAAA-1111" {
		t.Fatalf("depois de desfazer: %v", n3)
	}

	// auditoria: eventos sem valores
	rr, _ = o.call("GET", "/api/audit", nil)
	for _, w := range []string{"codes.import", "codes.reveal", "codes.use", "codes.undo"} {
		if !strings.Contains(rr.Body.String(), w) {
			t.Errorf("auditoria sem %s", w)
		}
	}
	// o código aparece só nas respostas de «next»; recusas
	for name, body := range map[string]map[string]any{
		"ação desconhecida":   {"Action": "x", "Project": "Senhas", "Name": "GitHub"},
		"item inexistente":    {"Action": "import", "Project": "Senhas", "Name": "Nada", "Text": "abc-123"},
		"texto sem códigos":   {"Action": "import", "Project": "Senhas", "Name": "GitHub", "Text": "  "},
		"código desconhecido": {"Action": "use", "Project": "Senhas", "Name": "GitHub", "ID": "zzz"},
	} {
		if rr, _ := o.call("POST", "/api/codes", body); rr.Code != 400 {
			t.Errorf("%s: %d, esperado 400", name, rr.Code)
		}
	}
	// limpar
	o.mustOK("POST", "/api/codes", map[string]any{"Action": "clear", "Project": "Senhas", "Name": "GitHub"})
	if rr, _ := o.call("POST", "/api/codes", map[string]any{"Action": "next", "Project": "Senhas", "Name": "GitHub"}); rr.Code != 404 {
		t.Errorf("next sem códigos: %d, esperado 404", rr.Code)
	}
}

func TestBackupCodesNeedReauthToRevealOrClear(t *testing.T) {
	o := newOpened(t)
	o.mustOK("POST", "/api/secret", map[string]any{"Project": "Senhas", "Name": "GitHub", "Value": "x-senha-1"})
	o.mustOK("POST", "/api/codes", map[string]any{"Action": "import", "Project": "Senhas", "Name": "GitHub", "Text": "AAAA-1111"})
	o.s.mu.Lock()
	o.s.Reauth = time.Minute
	o.s.reauthUntil = time.Now().Add(-time.Second) // a janela de confirmação já passou
	o.s.mu.Unlock()
	for _, a := range []string{"next", "clear"} {
		rr, out := o.call("POST", "/api/codes", map[string]any{"Action": a, "Project": "Senhas", "Name": "GitHub"})
		if rr.Code != 403 || out["code"] != "reauth" || strings.Contains(rr.Body.String(), "AAAA-1111") {
			t.Errorf("%s sem reautenticar: %d %s", a, rr.Code, rr.Body)
		}
	}
	// marcar como usado e ver contagens não exigem (não revelam nada)
	if rr, _ := o.call("GET", "/api/codes?project=Senhas&name=GitHub", nil); rr.Code != 200 {
		t.Errorf("contagens: %d", rr.Code)
	}
}
