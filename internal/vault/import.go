package vault

import (
	"fmt"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/importers"
)

// ImportItems stores imported entries as project secrets. Entries without a
// folder go to defaultProject. Identical entries (same name and value) are
// skipped; a clash with a different value gets a numeric suffix.
func (d *Data) ImportItems(items []importers.Item, defaultProject string) (added, skipped int, err error) {
	return d.ImportInto(items, defaultProject, "")
}

// ImportInto is ImportItems with a password category. Importing into the
// "Senhas" project puts everything there (folders of the other manager are
// ignored) and tags the logins with the category.
func (d *Data) ImportInto(items []importers.Item, defaultProject, category string) (added, skipped int, err error) {
	if defaultProject == "" {
		defaultProject = "Importados"
	}
	category = strings.TrimSpace(category)
	if len([]rune(category)) > 40 {
		return 0, 0, fmt.Errorf("categoria longa demais")
	}
	for _, it := range items {
		project := safeSecretName(it.Folder)
		if it.Folder == "" || defaultProject == "Senhas" {
			project = defaultProject
		}
		name := safeSecretName(it.Name)
		if _, err := d.EnsureProject(project); err != nil {
			return added, skipped, err
		}
		p := d.Projects[project]
		unique, dup := name, false
		for i := 2; ; i++ {
			ex, ok := p.Secrets[unique]
			if !ok {
				break
			}
			if ex.Value == it.Value && ex.Kind == it.Kind {
				dup = true
				break
			}
			unique = fmt.Sprintf("%s-%d", name, i)
		}
		if dup {
			skipped++
			continue
		}
		fields := make([]Field, 0, len(it.Fields))
		for _, f := range it.Fields {
			fields = append(fields, Field{Name: f.Name, Value: f.Value, Secret: f.Secret})
		}
		if err := d.SetSecret(project, unique, it.Value); err != nil {
			return added, skipped, err
		}
		s := p.Secrets[unique]
		s.Kind, s.Fields, s.Favorite = it.Kind, fields, it.Favorite
		if project == "Senhas" && category != "" && it.Kind == "login" {
			s.Category = category
		}
		if it.TOTP != "" {
			if _, _, err := TOTPCode(it.TOTP, time.Now()); err == nil {
				s.TOTP = strings.TrimSpace(it.TOTP)
			}
		}
		added++
	}
	d.addAudit("import.manager", fmt.Sprintf("%d itens (%d ignorados)", added, skipped))
	return added, skipped, nil
}
