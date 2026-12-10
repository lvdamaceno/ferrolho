package vault

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	trashDays      = 30
	maxTrash       = 300
	maxAttachSize  = 1 << 20
	maxAttachItems = 5
)

var kinds = map[string]bool{"": true, "login": true, "wifi": true, "card": true, "identity": true, "ssh": true, "license": true, "note": true}

// ---------- item access ----------

// Item returns a variable (env != "") or a project secret (env == "").
func (d *Data) Item(project, env, name string) (*Secret, error) {
	if env == "" {
		return d.GetSecret(project, name)
	}
	return d.GetVar(project, env, name)
}

// MetaUpdate replaces an item's metadata (the value itself is untouched).
type MetaUpdate struct {
	Kind       string     `json:"kind"`
	Fields     []Field    `json:"fields"`
	Tags       []string   `json:"tags"`
	Favorite   bool       `json:"favorite"`
	Category   *string    `json:"category"` // nil keeps the current category
	TOTP       string     `json:"totp"`
	RotateDays int        `json:"rotate_days"`
	ExpiresAt  *time.Time `json:"expires_at"`
}

func cleanTags(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || len(t) > 32 || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	sort.Strings(out)
	if len(out) > 20 {
		out = out[:20]
	}
	return out
}

// SetMeta updates metadata of an item.
func (d *Data) SetMeta(project, env, name string, m MetaUpdate) error {
	it, err := d.Item(project, env, name)
	if err != nil {
		return err
	}
	if !kinds[m.Kind] {
		return fmt.Errorf("tipo de item inválido %q", m.Kind)
	}
	if m.RotateDays < 0 || m.RotateDays > 3650 {
		return errors.New("prazo de rotação inválido")
	}
	if len(m.Fields) > 30 {
		return errors.New("campos demais (máximo 30)")
	}
	for i := range m.Fields {
		m.Fields[i].Name = strings.TrimSpace(m.Fields[i].Name)
		if m.Fields[i].Name == "" || len(m.Fields[i].Name) > 64 || len(m.Fields[i].Value) > 64<<10 {
			return errors.New("campo inválido (nome vazio ou valor muito grande)")
		}
	}
	if m.TOTP != "" {
		if _, _, err := TOTPCode(m.TOTP, time.Now()); err != nil {
			return err
		}
	}
	it.Kind, it.Fields, it.Tags, it.Favorite = m.Kind, m.Fields, cleanTags(m.Tags), m.Favorite
	if m.Category != nil {
		cat := strings.TrimSpace(*m.Category)
		if len([]rune(cat)) > maxCategoryName {
			return errors.New("nome da categoria muito longo")
		}
		it.Category = cat
	}
	it.TOTP, it.RotateDays, it.ExpiresAt = strings.TrimSpace(m.TOTP), m.RotateDays, m.ExpiresAt
	d.addAudit("item.meta", project+"/"+env+" "+name)
	return nil
}

// AddAttachment stores a small file inside an item.
func (d *Data) AddAttachment(project, env, name, fileName string, data []byte) error {
	it, err := d.Item(project, env, name)
	if err != nil {
		return err
	}
	if len(data) == 0 || len(data) > maxAttachSize {
		return errors.New("anexo vazio ou maior que 1 MiB")
	}
	fileName = strings.TrimSpace(fileName)
	if fileName == "" || len(fileName) > 128 {
		return errors.New("nome de arquivo inválido")
	}
	for i := range it.Attachments {
		if it.Attachments[i].Name == fileName {
			it.Attachments[i].Data = data
			d.addAudit("item.attach", project+"/"+env+" "+name+" "+fileName)
			return nil
		}
	}
	if len(it.Attachments) >= maxAttachItems {
		return errors.New("máximo de 5 anexos por item")
	}
	it.Attachments = append(it.Attachments, Attachment{Name: fileName, Data: data})
	d.addAudit("item.attach", project+"/"+env+" "+name+" "+fileName)
	return nil
}

func (d *Data) RemoveAttachment(project, env, name, fileName string) error {
	it, err := d.Item(project, env, name)
	if err != nil {
		return err
	}
	for i := range it.Attachments {
		if it.Attachments[i].Name == fileName {
			it.Attachments = append(it.Attachments[:i], it.Attachments[i+1:]...)
			d.addAudit("item.detach", project+"/"+env+" "+name+" "+fileName)
			return nil
		}
	}
	return errors.New("anexo não encontrado")
}

// ---------- trash ----------

// TrashItem is something deleted that can still be restored for 30 days.
type TrashItem struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"` // var, secret, env, project
	Project   string    `json:"project"`
	Env       string    `json:"env,omitempty"`
	Name      string    `json:"name,omitempty"`
	Secret    *Secret   `json:"secret,omitempty"`
	EnvData   *Env      `json:"env_data,omitempty"`
	ProjData  *Project  `json:"project_data,omitempty"`
	Group     string    `json:"group,omitempty"`
	DeletedAt time.Time `json:"deleted_at"`
}

func (d *Data) toTrash(t TrashItem) {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	t.ID, t.DeletedAt = hex.EncodeToString(b), time.Now().UTC()
	d.Trash = append(d.Trash, t)
	if len(d.Trash) > maxTrash {
		d.Trash = d.Trash[len(d.Trash)-maxTrash:]
	}
}

func (d *Data) purgeOldTrash(now time.Time) {
	keep := d.Trash[:0]
	for _, t := range d.Trash {
		if now.Sub(t.DeletedAt) < trashDays*24*time.Hour {
			keep = append(keep, t)
		}
	}
	d.Trash = keep
}

// RestoreTrash puts an item back; on a name clash it gets a "-restaurado" suffix (_RESTAURADO for variables).
func (d *Data) RestoreTrash(id string) error {
	for i, t := range d.Trash {
		if t.ID != id {
			continue
		}
		free := func(exists func(string) bool, n string, sep ...string) string {
			suffix := "-restaurado"
			if len(sep) > 0 {
				suffix = sep[0]
			}
			for exists(n) {
				n += suffix
			}
			return n
		}
		switch t.Kind {
		case "project":
			name := free(func(n string) bool { _, ok := d.Projects[n]; return ok }, t.Project)
			d.Projects[name] = t.ProjData
		case "env":
			p, err := d.EnsureProject(t.Project)
			if err != nil {
				return err
			}
			if p.Group == "" {
				p.Group = t.Group
			}
			p.Envs[free(func(n string) bool { _, ok := p.Envs[n]; return ok }, t.Env)] = t.EnvData
		case "var":
			e, err := d.EnsureEnv(t.Project, t.Env)
			if err != nil {
				return err
			}
			e.Vars[free(func(n string) bool { _, ok := e.Vars[n]; return ok }, t.Name, "_RESTAURADO")] = t.Secret
		case "secret":
			p, err := d.EnsureProject(t.Project)
			if err != nil {
				return err
			}
			p.Secrets[free(func(n string) bool { _, ok := p.Secrets[n]; return ok }, t.Name)] = t.Secret
		}
		d.Trash = append(d.Trash[:i], d.Trash[i+1:]...)
		d.addAudit("trash.restore", t.Kind+" "+t.Project+"/"+t.Env+" "+t.Name)
		return nil
	}
	return errors.New("item não está na lixeira")
}

func (d *Data) PurgeTrash(id string) error {
	for i, t := range d.Trash {
		if t.ID == id {
			d.Trash = append(d.Trash[:i], d.Trash[i+1:]...)
			d.addAudit("trash.purge", t.Kind+" "+t.Project+"/"+t.Env+" "+t.Name)
			return nil
		}
	}
	return errors.New("item não está na lixeira")
}

func (d *Data) EmptyTrash() {
	if len(d.Trash) > 0 {
		d.addAudit("trash.empty", fmt.Sprintf("%d itens", len(d.Trash)))
		d.Trash = nil
	}
}
