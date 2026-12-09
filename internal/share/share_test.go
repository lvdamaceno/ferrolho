package share

import (
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	priv, _ := NewKey()
	addr, err := Address(priv)
	if err != nil {
		t.Fatal(err)
	}
	text, err := Seal(addr, Payload{Name: "db-url", Value: "postgres://u:p@h/db", Note: "prod"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, "postgres") {
		t.Fatal("texto em claro no arquivo")
	}
	p, err := Open(priv, text)
	if err != nil || p.Value != "postgres://u:p@h/db" || p.Name != "db-url" || p.Note != "prod" {
		t.Fatalf("falhou: %+v %v", p, err)
	}
	// extra whitespace/line wrapping by chat apps must still open
	if _, err := Open(priv, "  "+strings.ReplaceAll(text, "\n", "\r\n")+"\n"); err != nil {
		t.Fatal(err)
	}
}

func TestWrongKeyAndTamper(t *testing.T) {
	a, _ := NewKey()
	b, _ := NewKey()
	addr, _ := Address(a)
	text, _ := Seal(addr, Payload{Name: "x", Value: "segredo"})
	if _, err := Open(b, text); err != ErrNotForYou {
		t.Fatalf("outra chave deveria falhar: %v", err)
	}
	lines := strings.Split(text, "\n")
	l := []byte(lines[2])
	if l[5] == 'A' {
		l[5] = 'B'
	} else {
		l[5] = 'A'
	}
	lines[2] = string(l)
	if _, err := Open(a, strings.Join(lines, "\n")); err == nil {
		t.Fatal("adulteração não detectada")
	}
}

func TestAddressValidation(t *testing.T) {
	priv, _ := NewKey()
	addr, _ := Address(priv)
	if _, err := Seal(addr[:len(addr)-3], Payload{Value: "x"}); err == nil {
		t.Fatal("endereço truncado aceito")
	}
	bad := []byte(addr)
	bad[12] = map[byte]byte{'a': 'b'}[bad[12]]
	if bad[12] == 0 {
		bad[12] = 'a'
	}
	if string(bad) != addr {
		if _, err := Seal(string(bad), Payload{Value: "x"}); err == nil {
			t.Fatal("erro de digitação aceito")
		}
	}
	if _, err := Seal("ferrolho1abc", Payload{Value: "x"}); err == nil {
		t.Fatal("endereço curto aceito")
	}
	f1, _ := Fingerprint(addr)
	f2, _ := Fingerprint(strings.ToUpper(addr))
	if f1 == "" || f1 != f2 || len(f1) != 9 {
		t.Fatalf("fingerprint: %q %q", f1, f2)
	}
}
