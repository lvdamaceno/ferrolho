package vault

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseBackupCodes(t *testing.T) {
	got, err := ParseBackupCodes("1. abcd-1111\n2) abcd-2222\n- abcd-3333\n\nabcd-1111, abcd-4444;abcd-5555\r\n  6: abcd-6666  ")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"abcd-1111", "abcd-2222", "abcd-3333", "abcd-4444", "abcd-5555", "abcd-6666"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("códigos = %v, esperado %v", got, want)
	}
	for name, in := range map[string]string{"vazio": "  \n ", "curto": "ab", "longo": strings.Repeat("x", 65)} {
		if _, err := ParseBackupCodes(in); err == nil {
			t.Errorf("%s deveria falhar", name)
		}
	}
	var many []string
	for i := 0; i < 101; i++ {
		many = append(many, "codigo-"+strings.Repeat("a", 3)+string(rune('A'+i%26))+strings.Repeat("b", i/26))
	}
	if _, err := ParseBackupCodes(strings.Join(many, "\n")); err == nil {
		t.Error("mais de 100 códigos deveria falhar")
	}
}

func codesData(t *testing.T) *Data {
	t.Helper()
	d := newData()
	if err := d.SetSecret("Senhas", "GitHub", "senha-do-github"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ImportBackupCodes("Senhas", "GitHub", []string{"AAAA-1111", "BBBB-2222", "CCCC-3333"}, false); err != nil {
		t.Fatal(err)
	}
	return &d
}

func TestBackupCodesRevealDoesNotConsume(t *testing.T) {
	d := codesData(t)
	id1, c1, left, err := d.NextBackupCode("Senhas", "GitHub")
	if err != nil || c1 != "AAAA-1111" || left != 3 {
		t.Fatalf("primeiro: %s %v %d %v", c1, id1, left, err)
	}
	// revelar de novo (ou copiar) devolve o mesmo código: nada foi consumido
	if id2, c2, left2, _ := d.NextBackupCode("Senhas", "GitHub"); id2 != id1 || c2 != c1 || left2 != 3 {
		t.Fatalf("revelar não pode consumir: %s %s %d", id2, c2, left2)
	}
	s, _ := d.GetSecret("Senhas", "GitHub")
	if l, u := BackupCodeCounts(s); l != 3 || u != 0 {
		t.Fatalf("contagem após revelar: %d/%d", l, u)
	}
	// só a ação explícita consome; o código usado sai da próxima seleção
	if err := d.MarkBackupCodeUsed("Senhas", "GitHub", id1); err != nil {
		t.Fatal(err)
	}
	id2, c2, left, _ := d.NextBackupCode("Senhas", "GitHub")
	if c2 != "BBBB-2222" || left != 2 || id2 == id1 {
		t.Fatalf("depois de usar: %s %d", c2, left)
	}
	// marcar duas vezes é inofensivo; id desconhecido é erro
	if err := d.MarkBackupCodeUsed("Senhas", "GitHub", id1); err != nil {
		t.Errorf("marcar de novo: %v", err)
	}
	if err := d.MarkBackupCodeUsed("Senhas", "GitHub", "nao-existe"); err == nil {
		t.Error("id desconhecido deveria falhar")
	}
	// desfazer devolve o código à lista, na ordem original
	if err := d.UndoBackupCodeUsed("Senhas", "GitHub", id1); err != nil {
		t.Fatal(err)
	}
	if _, c, left, _ := d.NextBackupCode("Senhas", "GitHub"); c != "AAAA-1111" || left != 3 {
		t.Fatalf("depois de desfazer: %s %d", c, left)
	}
	// esgotados
	for _, c := range d.Projects["Senhas"].Secrets["GitHub"].BackupCodes {
		_ = d.MarkBackupCodeUsed("Senhas", "GitHub", c.ID)
	}
	if _, _, _, err := d.NextBackupCode("Senhas", "GitHub"); err == nil {
		t.Fatal("sem códigos disponíveis deveria falhar")
	}
}

func TestBackupCodesImportModesAndAudit(t *testing.T) {
	d := codesData(t)
	id, _, _, _ := d.NextBackupCode("Senhas", "GitHub")
	_ = d.MarkBackupCodeUsed("Senhas", "GitHub", id)
	// acrescentar ignora repetidos, inclusive o já usado
	n, err := d.ImportBackupCodes("Senhas", "GitHub", []string{"AAAA-1111", "DDDD-4444"}, false)
	if err != nil || n != 1 {
		t.Fatalf("acrescentar: %d %v", n, err)
	}
	s, _ := d.GetSecret("Senhas", "GitHub")
	if l, u := BackupCodeCounts(s); l != 3 || u != 1 {
		t.Fatalf("contagem: %d/%d", l, u)
	}
	// substituir troca tudo
	if n, _ = d.ImportBackupCodes("Senhas", "GitHub", []string{"ZZZZ-9999"}, true); n != 1 {
		t.Fatalf("substituir: %d", n)
	}
	if l, u := BackupCodeCounts(s); l != 1 || u != 0 {
		t.Fatalf("depois de substituir: %d/%d", l, u)
	}
	if _, err := d.ImportBackupCodes("Senhas", "nao-existe", []string{"abc"}, false); err == nil {
		t.Error("item inexistente deveria falhar")
	}
	if err := d.ClearBackupCodes("Senhas", "GitHub"); err != nil || len(s.BackupCodes) != 0 {
		t.Fatalf("limpar: %v", err)
	}
	// nenhum código nos registros
	b, _ := json.Marshal(d.Audit)
	for _, bad := range []string{"AAAA-1111", "BBBB-2222", "CCCC-3333", "DDDD-4444", "ZZZZ-9999"} {
		if strings.Contains(string(b), bad) {
			t.Fatalf("a auditoria não pode conter códigos: %s", b)
		}
	}
	if !strings.Contains(string(b), "codes.import") || !strings.Contains(string(b), "codes.clear") {
		t.Errorf("auditoria sem os eventos: %s", b)
	}
}

func TestBackupCodesLimit(t *testing.T) {
	d := codesData(t)
	var many []string
	for i := 0; i < 99; i++ {
		many = append(many, "extra-"+strings.Repeat("x", i+1))
	}
	if _, err := d.ImportBackupCodes("Senhas", "GitHub", many, false); err == nil {
		t.Fatal("passar de 100 no total deveria falhar")
	}
	s, _ := d.GetSecret("Senhas", "GitHub")
	if len(s.BackupCodes) != 3 {
		t.Fatalf("uma importação recusada não pode alterar a lista: %d", len(s.BackupCodes))
	}
}
