package main

import (
	"fmt"
	"strings"

	"github.com/lvdamaceno/ferrolho/internal/macapp"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/web"
)

const menuMaxExpiring = 8

// appMenu wires the macOS menu bar icon to the running server.
func appMenu(s *web.Server, open func()) macapp.Menu {
	return macapp.Menu{
		Open:     open,
		Lock:     s.LockNow,
		Unlocked: s.Unlocked,
		Info:     func() []string { return menuLines(s.MenuSummary()) },
		Password: func() string {
			p, _ := vault.GeneratePassword(20, true)
			return p
		},
	}
}

// menuLines writes the summary for the menu; a leading tab means "inside the
// submenu of the line above". Only counts and names, never values.
func menuLines(m web.MenuSummary) []string {
	if !m.Unlocked {
		return nil
	}
	lines := []string{strings.Join([]string{
		count(m.Projects, "projeto", "projetos"),
		count(m.Vars, "variável", "variáveis"),
		count(m.Secrets, "segredo", "segredos"),
	}, " · ")}
	if m.Weak > 0 {
		lines = append(lines, "⚠︎ "+count(m.Weak, "senha fraca", "senhas fracas"))
	}
	if m.Reused > 0 {
		lines = append(lines, "⚠︎ "+count(m.Reused, "senha repetida", "senhas repetidas"))
	}
	if m.Old > 0 {
		lines = append(lines, "⚠︎ "+count(m.Old, "item para trocar", "itens para trocar"))
	}
	if n := len(m.Expiring); n > 0 {
		lines = append(lines, "⏰ "+count(n, "item vencendo ou vencido", "itens vencendo ou vencidos"))
		oneLine := strings.NewReplacer("\n", " ", "\r", " ", "\t", " ")
		for _, it := range m.Expiring[:min(n, menuMaxExpiring)] {
			lines = append(lines, "\t"+oneLine.Replace(fmt.Sprintf("%s / %s (%s)", it.Project, it.Name, it.Detail)))
		}
		if n > menuMaxExpiring {
			lines = append(lines, fmt.Sprintf("\te mais %d…", n-menuMaxExpiring))
		}
	}
	return lines
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
