package shamir

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func TestSplitCombine(t *testing.T) {
	secret := make([]byte, 32)
	rand.Read(secret)
	shares, err := Split(secret, 5, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, pick := range [][]int{{0, 1, 2}, {4, 2, 0}, {1, 3, 4}, {0, 1, 2, 3, 4}} {
		var sub [][]byte
		for _, i := range pick {
			sub = append(sub, shares[i])
		}
		got, err := Combine(sub)
		if err != nil || !bytes.Equal(got, secret) {
			t.Fatalf("falhou com %v: %v", pick, err)
		}
	}
	two, _ := Combine(shares[:2])
	if bytes.Equal(two, secret) {
		t.Fatal("2 partes não deveriam bastar")
	}
	if _, err := Split(secret, 2, 3); err == nil {
		t.Fatal("n<k aceito")
	}
	if _, err := Combine([][]byte{shares[0], shares[0]}); err == nil {
		t.Fatal("parte repetida aceita")
	}
}
