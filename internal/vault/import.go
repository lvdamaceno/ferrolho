package vault

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/importers"
)

// Modos para um item que já existe no cofre.
const (
	DupKeep   = "keep"   // mantém as duas: o importado ganha um sufixo numérico (padrão, comportamento antigo)
	DupSkip   = "skip"   // ignora o importado
	DupUpdate = "update" // substitui o existente pelos dados do importado
)

// ImportOptions controla uma importação.
type ImportOptions struct {
	DefaultProject string
	Category       string
	OnDuplicate    string // DupKeep (padrão), DupSkip ou DupUpdate
	DryRun         bool   // só conta; não altera o cofre
	// Decide, se informado, é chamado a cada conflito e devolve DupKeep, DupSkip ou DupUpdate
	// (vazio usa OnDuplicate). Nunca recebe senhas. Ignorado em DryRun.
	Decide func(ImportConflict) string
}

// ImportConflict descreve um conflito sem expor valores secretos.
type ImportConflict struct {
	Project  string // projeto onde o item existente está
	Existing string // nome do item existente
	Incoming string // nome do item importado
	Site     string // host da conta, se houver
	User     string // usuário da conta, se houver
}

// ImportReport resume o que aconteceu (ou aconteceria, em DryRun) com cada item.
//   - New: não existia.
//   - Identical: já existia igual (mesmo nome, tipo e valor, ou mesma conta com a mesma senha); sempre ignorado.
//   - Conflicts: existe uma entrada para a mesma conta (tipo login, mesmo site e usuário) ou o mesmo nome, mas
//     com outro valor. O modo escolhido decide: Added (manter as duas), Skipped ou Updated.
type ImportReport struct {
	New, Identical, Conflicts int
	Added, Skipped, Updated   int
	List                      []ImportConflict // os conflitos (no máximo MaxImportList), sem valores secretos
}

// MaxImportList limita quantos conflitos entram em ImportReport.List.
const MaxImportList = 200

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
	r, err := d.ImportWith(items, ImportOptions{DefaultProject: defaultProject, Category: category})
	return r.New + r.Added, r.Skipped + r.Identical, err
}

// importHost devolve o host normalizado de um endereço salvo (sem esquema, "www.", porta ou caminho).
func importHost(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(strings.TrimSuffix(u.Hostname(), ".")), "www.")
}

func fieldByNames(fs []Field, names ...string) string {
	for _, f := range fs {
		n := strings.ToLower(strings.TrimSpace(f.Name))
		for _, w := range names {
			if n == w && f.Value != "" {
				return f.Value
			}
		}
	}
	return ""
}

// accountKey identifica a conta de um login (site + usuário); vazio se faltar um dos dois.
func accountKey(kind string, fs []Field) string {
	if kind != "login" {
		return ""
	}
	host := importHost(fieldByNames(fs, "url", "site", "link", "website"))
	user := strings.ToLower(strings.TrimSpace(fieldByNames(fs, "usuário", "usuario", "user", "username", "e-mail", "email", "login")))
	if host == "" || user == "" {
		return ""
	}
	return host + "\x00" + user
}

func toFields(in []importers.Field) []Field {
	out := make([]Field, 0, len(in))
	for _, f := range in {
		out = append(out, Field{Name: f.Name, Value: f.Value, Secret: f.Secret})
	}
	return out
}

// ImportWith importa os itens conforme as opções. Em DryRun nada é gravado: o
// cálculo roda numa cópia, então itens repetidos dentro do próprio arquivo também são contados.
func (d *Data) ImportWith(items []importers.Item, o ImportOptions) (ImportReport, error) {
	var rep ImportReport
	switch o.OnDuplicate {
	case "":
		o.OnDuplicate = DupKeep
	case DupKeep, DupSkip, DupUpdate:
	default:
		return rep, fmt.Errorf("modo de duplicados inválido %q (use keep, skip ou update)", o.OnDuplicate)
	}
	if o.DryRun {
		raw, err := json.Marshal(d)
		if err != nil {
			return rep, err
		}
		cp := &Data{}
		if err := json.Unmarshal(raw, cp); err != nil {
			return rep, err
		}
		cp.normalize()
		o.DryRun, o.Decide = false, nil
		return cp.ImportWith(items, o)
	}
	defaultProject := o.DefaultProject
	if defaultProject == "" {
		defaultProject = "Importados"
	}
	category := strings.TrimSpace(o.Category)
	if len([]rune(category)) > 40 {
		return rep, fmt.Errorf("categoria longa demais")
	}
	for _, it := range items {
		if err := d.importOne(it, defaultProject, category, o, &rep); err != nil {
			return rep, err
		}
	}
	d.addAudit("import.manager", fmt.Sprintf("%d novos, %d iguais, %d conflitos (%d mantidos, %d ignorados, %d atualizados)",
		rep.New, rep.Identical, rep.Conflicts, rep.Added, rep.Skipped, rep.Updated))
	return rep, nil
}

// addImported grava o item com um nome livre (acrescenta -2, -3… se preciso).
func (d *Data) addImported(project, name string, it importers.Item, fields []Field, category string, rep *ImportReport) error {
	p := d.Projects[project]
	unique := name
	for i := 2; ; i++ {
		if _, ok := p.Secrets[unique]; !ok {
			break
		}
		unique = fmt.Sprintf("%s-%d", name, i)
	}
	if err := d.SetSecret(project, unique, it.Value); err != nil {
		return err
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
	return nil
}

// importOne processa um item da importação.
func (d *Data) importOne(it importers.Item, defaultProject, category string, o ImportOptions, rep *ImportReport) error {
	project := safeSecretName(it.Folder)
	if it.Folder == "" || defaultProject == "Senhas" {
		project = defaultProject
	}
	name := safeSecretName(it.Name)
	if _, err := d.EnsureProject(project); err != nil {
		return err
	}
	p := d.Projects[project]
	fields := toFields(it.Fields)

	// 1. mesma conta (site + usuário) com outro nome
	var conflict string
	if key := accountKey(it.Kind, fields); key != "" {
		for _, k := range SortedKeys(p.Secrets) {
			if ex := p.Secrets[k]; accountKey(ex.Kind, ex.Fields) == key {
				if ex.Value == it.Value {
					rep.Identical++
					return nil
				}
				conflict = k
				break
			}
		}
	}
	// 2. mesmo nome (ou nome com sufixo) e tipo
	if conflict == "" {
		unique := name
		for i := 2; ; i++ {
			ex, ok := p.Secrets[unique]
			if !ok {
				break
			}
			if ex.Kind == it.Kind {
				if ex.Value == it.Value {
					rep.Identical++
					return nil
				}
				if conflict == "" && unique == name {
					conflict = unique
				}
			}
			unique = fmt.Sprintf("%s-%d", name, i)
		}
	}
	if conflict == "" {
		if err := d.addImported(project, name, it, fields, category, rep); err != nil {
			return err
		}
		rep.New++
		return nil
	}
	rep.Conflicts++
	mode := o.OnDuplicate
	c := ImportConflict{Project: project, Existing: conflict, Incoming: name}
	if ex := p.Secrets[conflict]; ex != nil {
		c.Site = importHost(fieldByNames(ex.Fields, "url", "site", "link", "website"))
		c.User = fieldByNames(ex.Fields, "usuário", "usuario", "user", "username", "e-mail", "email", "login")
	}
	if len(rep.List) < MaxImportList {
		rep.List = append(rep.List, c)
	}
	if o.Decide != nil {
		switch m := o.Decide(c); m {
		case DupKeep, DupSkip, DupUpdate:
			mode = m
		case "":
		default:
			return fmt.Errorf("decisão inválida %q", m)
		}
	}
	switch mode {
	case DupSkip:
		rep.Skipped++
	case DupUpdate:
		ex := p.Secrets[conflict]
		if err := d.SetSecret(project, conflict, it.Value); err != nil {
			return err
		}
		ex.Kind, ex.Fields = it.Kind, fields
		ex.Favorite = ex.Favorite || it.Favorite
		if it.TOTP != "" {
			if _, _, err := TOTPCode(it.TOTP, time.Now()); err == nil {
				ex.TOTP = strings.TrimSpace(it.TOTP)
			}
		}
		rep.Updated++
	default:
		if err := d.addImported(project, name, it, fields, category, rep); err != nil {
			return err
		}
		rep.Added++
	}
	return nil
}
