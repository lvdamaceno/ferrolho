package main

import (
	"strings"
	"testing"

	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/web"
)

func TestMenuLines(t *testing.T) {
	if menuLines(web.MenuSummary{}, true) != nil {
		t.Fatal("travado não mostra resumo")
	}
	m := web.MenuSummary{Unlocked: true, Projects: 1, Vars: 2, Expiring: []vault.ItemRef{{Project: "a", Name: "b\tc", Detail: "2026-01-01"}}}
	pt, en := strings.Join(menuLines(m, true), "|"), strings.Join(menuLines(m, false), "|")
	if pt != "1 projeto · 2 variáveis · 0 segredos|⏰ 1 item vencendo ou vencido|\ta / b c (2026-01-01)" {
		t.Fatalf("%q", pt)
	}
	if !strings.HasPrefix(en, "1 project · 2 variables · 0 secrets|") {
		t.Fatalf("%q", en)
	}
}
