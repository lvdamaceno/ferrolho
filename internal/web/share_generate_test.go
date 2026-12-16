package web

import (
	"strings"
	"testing"
)

func TestShareSendGeneratesWithoutLeakingOrSaving(t *testing.T) {
	o := newOpened(t)
	_, addr := o.call("GET", "/api/share/address", nil)
	a, _ := addr["address"].(string)

	// sem "save": a senha nasce, é cifrada e não fica em lugar nenhum daqui
	rr, sent := o.call("POST", "/api/share/send", map[string]any{"To": a, "Name": "SENHA_NOVA", "Generate": map[string]any{"Length": 24, "Symbols": true}})
	text, _ := sent["text"].(string)
	if rr.Code != 200 || text == "" || sent["generated"] != true || sent["saved"] != "" {
		t.Fatalf("send com senha gerada: %d %s", rr.Code, rr.Body)
	}
	for _, k := range []string{"value", "password", "senha"} {
		if _, ok := sent[k]; ok {
			t.Errorf("a resposta não pode devolver a senha (campo %q)", k)
		}
	}
	if rr, _ := o.call("GET", "/api/tree", nil); strings.Contains(rr.Body.String(), "SENHA_NOVA") {
		t.Fatal("sem escolha explícita nenhum item local pode ser criado")
	}

	// o destinatário recebe uma senha de 24 caracteres
	_, got := o.call("POST", "/api/share/receive", map[string]any{"Text": text, "Project": "recebidos", "Env": "dev", "Name": "SENHA_NOVA"})
	name, _ := got["name"].(string)
	_, rev := o.call("GET", "/api/reveal?project=recebidos&env=dev&key="+name, nil)
	pw, _ := rev["value"].(string)
	if len([]rune(pw)) != 24 {
		t.Fatalf("senha recebida: %q", pw)
	}
	if strings.Contains(text, pw) || strings.Contains(sent["fingerprint"].(string), pw) {
		t.Fatal("o texto cifrado não pode conter a senha em claro")
	}
	// a auditoria registra que foi gerada, sem o valor
	rr, _ = o.call("GET", "/api/audit", nil)
	if !strings.Contains(rr.Body.String(), "senha gerada") || strings.Contains(rr.Body.String(), pw) {
		t.Errorf("auditoria: %s", rr.Body)
	}
}

func TestShareSendGenerateAndSaveCopy(t *testing.T) {
	o := newOpened(t)
	_, addr := o.call("GET", "/api/share/address", nil)
	a, _ := addr["address"].(string)

	rr, sent := o.call("POST", "/api/share/send", map[string]any{"To": a, "Name": "Banco", "Generate": map[string]any{"Length": 20, "Symbols": false},
		"Save": map[string]any{"Project": "Senhas", "Name": "Banco do João"}})
	text, _ := sent["text"].(string)
	if rr.Code != 200 || sent["saved"] != "Senhas / Banco do João" {
		t.Fatalf("send com cópia: %d %s", rr.Code, rr.Body)
	}
	_, mine := o.call("GET", "/api/reveal?project=Senhas&key=Banco+do+Jo%C3%A3o", nil)
	copyPw, _ := mine["value"].(string)
	if len([]rune(copyPw)) != 20 {
		t.Fatalf("cópia guardada: %v", mine)
	}
	// a cópia guardada é exatamente a senha que o destinatário recebe
	_, got := o.call("POST", "/api/share/receive", map[string]any{"Text": text, "Project": "dest", "Env": "dev", "Name": "X"})
	_, rev := o.call("GET", "/api/reveal?project=dest&env=dev&key="+got["name"].(string), nil)
	if rev["value"] != copyPw {
		t.Errorf("a cópia (%q) difere da enviada (%v)", copyPw, rev["value"])
	}
	if strings.ContainsAny(copyPw, "!@#$%^&*()-_=+[]{}:,.?") {
		t.Errorf("Symbols=false não pode gerar símbolos: %q", copyPw)
	}
	// com nome vazio em "save" usa o nome do envio
	rr, sent = o.call("POST", "/api/share/send", map[string]any{"To": a, "Name": "Wifi", "Generate": map[string]any{"Length": 16}, "Save": map[string]any{"Project": "Senhas"}})
	if rr.Code != 200 || sent["saved"] != "Senhas / Wifi" {
		t.Errorf("nome padrão da cópia: %d %s", rr.Code, rr.Body)
	}
}

func TestShareSendGenerateRefusalsCreateNothing(t *testing.T) {
	o := newOpened(t)
	_, addr := o.call("GET", "/api/share/address", nil)
	a, _ := addr["address"].(string)
	gen := map[string]any{"Length": 24, "Symbols": true}
	save := map[string]any{"Project": "NaoDeveExistir", "Name": "item"}

	for name, body := range map[string]map[string]any{
		"valor digitado junto com gerar": {"To": a, "Name": "n", "Value": "digitado", "Generate": gen},
		"cópia sem gerar":                {"To": a, "Name": "n", "Value": "digitado", "Save": save},
		"tamanho inválido":               {"To": a, "Name": "n", "Generate": map[string]any{"Length": 3}, "Save": save},
		"destinatário inválido":          {"To": "lixo", "Name": "n", "Generate": gen, "Save": save},
		"cópia sem projeto":              {"To": a, "Name": "n", "Generate": gen, "Save": map[string]any{"Name": "x"}},
		"nome de cópia inválido":         {"To": a, "Name": "n", "Generate": gen, "Save": map[string]any{"Project": "NaoDeveExistir", "Name": "///"}},
	} {
		rr, out := o.call("POST", "/api/share/send", body)
		if rr.Code != 400 || out["text"] != nil {
			t.Errorf("%s: %d %s", name, rr.Code, rr.Body)
		}
	}
	if rr, _ := o.call("GET", "/api/tree", nil); strings.Contains(rr.Body.String(), "NaoDeveExistir") {
		t.Fatal("um pedido recusado criou item ou projeto local")
	}
}
