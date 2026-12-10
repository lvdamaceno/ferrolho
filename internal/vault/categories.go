package vault

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	maxCategories   = 30
	maxCategoryName = 40
)

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Category groups saved passwords (E-mail, Social networks, Internal tools...).
type Category struct {
	Name  string `json:"name"`
	Icon  string `json:"icon,omitempty"`
	Color string `json:"color,omitempty"`
}

// SetCategories replaces the category list. renames maps an old category name to
// its new one, so the passwords that used it follow along.
func (d *Data) SetCategories(list []Category, renames map[string]string) error {
	if len(list) > maxCategories {
		return fmt.Errorf("categorias demais (máximo %d)", maxCategories)
	}
	seen := map[string]bool{}
	for i := range list {
		c := &list[i]
		c.Name, c.Icon = strings.TrimSpace(c.Name), strings.TrimSpace(c.Icon)
		if c.Name == "" || len([]rune(c.Name)) > maxCategoryName {
			return errors.New("nome de categoria vazio ou longo demais")
		}
		if seen[strings.ToLower(c.Name)] {
			return fmt.Errorf("categoria repetida: %q", c.Name)
		}
		seen[strings.ToLower(c.Name)] = true
		if len(c.Icon) > 24 {
			return errors.New("ícone inválido")
		}
		if c.Color != "" && !colorRe.MatchString(c.Color) {
			return errors.New("cor inválida")
		}
	}
	if len(renames) > 0 {
		for _, p := range d.Projects {
			for _, s := range p.Secrets {
				if to, ok := renames[s.Category]; ok && s.Category != "" {
					s.Category = to
				}
			}
		}
	}
	d.Categories = list
	d.addAudit("categories.set", fmt.Sprintf("%d categorias", len(list)))
	return nil
}
