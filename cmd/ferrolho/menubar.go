package main

import (
	"fmt"
	"strings"

	"github.com/lvdamaceno/ferrolho/internal/macapp"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/web"
	"github.com/lvdamaceno/ferrolho/internal/wintray"
)

const menuMaxExpiring = 8

func newPassword() string {
	p, _ := vault.GeneratePassword(20, true)
	return p
}

// trayMenu wires the Windows tray icon to the running server.
func trayMenu(s *web.Server, open, quit func()) wintray.Menu {
	return wintray.Menu{
		Open:     open,
		Quit:     quit,
		Lock:     s.LockNow,
		Unlocked: s.Unlocked,
		Info:     func(pt bool) []string { return menuLines(s.MenuSummary(), pt) },
		Password: newPassword,
	}
}

// appMenu wires the macOS menu bar icon to the running server.
func appMenu(s *web.Server, open func()) macapp.Menu {
	return macapp.Menu{
		Open:     open,
		Lock:     s.LockNow,
		Unlocked: s.Unlocked,
		Info:     func() []string { return menuLines(s.MenuSummary(), true) }, // o menu do Mac é em português
		Password: newPassword,
	}
}

// menuLines writes the summary for the menu; a leading tab means "inside the
// submenu of the line above". Only counts and names, never values.
func menuLines(m web.MenuSummary, pt bool) []string {
	if !m.Unlocked {
		return nil
	}
	n := func(n int, onePT, manyPT, oneEN, manyEN string) string {
		one, many := oneEN, manyEN
		if pt {
			one, many = onePT, manyPT
		}
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %s", n, many)
	}
	lines := []string{strings.Join([]string{
		n(m.Projects, "projeto", "projetos", "project", "projects"),
		n(m.Vars, "variável", "variáveis", "variable", "variables"),
		n(m.Secrets, "segredo", "segredos", "secret", "secrets"),
	}, " · ")}
	if m.Weak > 0 {
		lines = append(lines, "⚠︎ "+n(m.Weak, "senha fraca", "senhas fracas", "weak password", "weak passwords"))
	}
	if m.Reused > 0 {
		lines = append(lines, "⚠︎ "+n(m.Reused, "senha repetida", "senhas repetidas", "reused password", "reused passwords"))
	}
	if m.Old > 0 {
		lines = append(lines, "⚠︎ "+n(m.Old, "item para trocar", "itens para trocar", "item to rotate", "items to rotate"))
	}
	if total := len(m.Expiring); total > 0 {
		lines = append(lines, "⏰ "+n(total, "item vencendo ou vencido", "itens vencendo ou vencidos", "item expiring or expired", "items expiring or expired"))
		oneLine := strings.NewReplacer("\n", " ", "\r", " ", "\t", " ")
		for _, it := range m.Expiring[:min(total, menuMaxExpiring)] {
			lines = append(lines, "\t"+oneLine.Replace(fmt.Sprintf("%s / %s (%s)", it.Project, it.Name, it.Detail)))
		}
		if total > menuMaxExpiring {
			more := fmt.Sprintf("and %d more…", total-menuMaxExpiring)
			if pt {
				more = fmt.Sprintf("e mais %d…", total-menuMaxExpiring)
			}
			lines = append(lines, "\t"+more)
		}
	}
	return lines
}
