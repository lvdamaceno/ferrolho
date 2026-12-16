package web

import (
	"strings"
	"testing"
)

// Receber em duas etapas: a pré-visualização mostra nome e destino sem gravar nem expor valor/observação;
// colisão exige autorização explícita (token) e é revalidada na gravação.
func TestShareReceivePreviewAndCollision(t *testing.T) {
	o := newOpened(t)
	_, addr := o.call("GET", "/api/share/address", nil)
	a, _ := addr["address"].(string)
	seal := func(value string) string {
		_, sent := o.call("POST", "/api/share/send", map[string]any{"To": a, "Name": "TOKEN_API", "Value": value, "Note": "FICT-nota-sensivel"})
		text, _ := sent["text"].(string)
		return text
	}
	msg := seal("FICT-valor-1")

	rr, pv := o.call("POST", "/api/share/preview", map[string]any{"Text": msg, "Project": "dest"})
	if rr.Code != 200 || pv["name"] != "TOKEN_API" || pv["exists"] != false || pv["new_project"] != true || pv["has_note"] != true {
		t.Fatalf("preview: %d %s", rr.Code, rr.Body)
	}
	if strings.Contains(rr.Body.String(), "FICT-valor-1") || strings.Contains(rr.Body.String(), "FICT-nota-sensivel") {
		t.Fatal("a pré-visualização não pode devolver o valor nem a observação")
	}
	if r2, _ := o.call("GET", "/api/tree", nil); strings.Contains(r2.Body.String(), `"dest"`) {
		t.Fatal("a pré-visualização não pode criar o projeto")
	}

	if rr, _ := o.call("POST", "/api/share/receive", map[string]any{"Text": msg, "Project": "dest"}); rr.Code != 200 {
		t.Fatalf("1º receive: %d %s", rr.Code, rr.Body)
	}
	// repetida: 409 (o valor guardado não muda: coberto nos testes do cofre)
	msg2 := seal("FICT-valor-2")
	if rr, _ := o.call("POST", "/api/share/receive", map[string]any{"Text": msg2, "Project": "dest"}); rr.Code != 409 {
		t.Fatalf("colisão deveria dar 409, veio %d %s", rr.Code, rr.Body)
	}
	// a pré-visualização agora acusa a colisão e dá o token
	_, pv = o.call("POST", "/api/share/preview", map[string]any{"Text": msg2, "Project": "dest"})
	tok, _ := pv["replace_token"].(string)
	if pv["exists"] != true || tok == "" {
		t.Fatalf("preview deveria acusar colisão: %v", pv)
	}
	// renomear resolve
	if rr, got := o.call("POST", "/api/share/receive", map[string]any{"Text": msg2, "Project": "dest", "Name": "TOKEN_API_2"}); rr.Code != 200 || got["name"] != "TOKEN_API_2" {
		t.Fatalf("renomear: %d %s", rr.Code, rr.Body)
	}
	// token errado/vencido: 409
	if rr, _ := o.call("POST", "/api/share/receive", map[string]any{"Text": msg2, "Project": "dest", "ReplaceAt": "2000-01-01T00:00:00Z"}); rr.Code != 409 {
		t.Fatalf("token vencido deveria dar 409, veio %d", rr.Code)
	}
	// token certo: substitui
	if rr, _ := o.call("POST", "/api/share/receive", map[string]any{"Text": msg2, "Project": "dest", "ReplaceAt": tok}); rr.Code != 200 {
		t.Fatalf("substituição autorizada: %d %s", rr.Code, rr.Body)
	}
	// o mesmo token já foi usado (o item mudou): não vale de novo
	msg3 := seal("FICT-valor-3")
	if rr, _ := o.call("POST", "/api/share/receive", map[string]any{"Text": msg3, "Project": "dest", "ReplaceAt": tok}); rr.Code != 409 {
		t.Fatalf("token reaproveitado deveria dar 409, veio %d", rr.Code)
	}
}
