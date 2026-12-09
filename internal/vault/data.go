package vault

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	maxHistory = 10
	maxAudit   = 500
)

// Project/environment/secret names may contain any letter or digit (accents included).
var nameRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}._ -]{0,63}$`)
var keyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,127}$`)

// Data is the decrypted content of the vault.
type Data struct {
	Projects map[string]*Project `json:"projects"`
	Settings Settings            `json:"settings"`
	Audit    []AuditEntry        `json:"audit"`
}

// RenderKey is one Render API key. Render keys are scoped to a single
// workspace, so users with several workspaces keep one key per workspace.
type RenderKey struct {
	Label string `json:"label"`
	Key   string `json:"key"`
}

type Settings struct {
	RenderAPIKey string      `json:"render_api_key,omitempty"` // legacy single key, migrated to RenderKeys
	RenderKeys   []RenderKey `json:"render_keys,omitempty"`
}

type Project struct {
	Group   string             `json:"group,omitempty"` // parent folder in the UI, e.g. the Render workspace
	Envs    map[string]*Env    `json:"envs"`
	Secrets map[string]*Secret `json:"secrets"` // free-form: tokens, keys, notes, PEMs
	Notes   string             `json:"notes,omitempty"`
}

type Env struct {
	Vars            map[string]*Secret `json:"vars"`
	RenderServiceID string             `json:"render_service_id,omitempty"`
	RenderWorkspace string             `json:"render_workspace,omitempty"` // display name of the Render workspace
	RenderKeyLabel  string             `json:"render_key_label,omitempty"` // which stored API key reaches this service
}

type Secret struct {
	Value     string         `json:"value"`
	UpdatedAt time.Time      `json:"updated_at"`
	History   []HistoryEntry `json:"history,omitempty"`
}

type HistoryEntry struct {
	Value string    `json:"value"`
	At    time.Time `json:"at"`
}

type AuditEntry struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"`
	Detail string    `json:"detail"`
}

func newData() Data {
	d := Data{}
	d.normalize()
	return d
}

func (d *Data) normalize() {
	if d.Settings.RenderAPIKey != "" {
		d.Settings.RenderKeys = append(d.Settings.RenderKeys, RenderKey{Label: "default", Key: d.Settings.RenderAPIKey})
		d.Settings.RenderAPIKey = ""
	}
	if d.Projects == nil {
		d.Projects = map[string]*Project{}
	}
	for _, p := range d.Projects {
		if p.Envs == nil {
			p.Envs = map[string]*Env{}
		}
		if p.Secrets == nil {
			p.Secrets = map[string]*Secret{}
		}
		for _, e := range p.Envs {
			if e.Vars == nil {
				e.Vars = map[string]*Secret{}
			}
		}
	}
}

func (d *Data) addAudit(action, detail string) {
	d.Audit = append(d.Audit, AuditEntry{At: time.Now().UTC(), Action: action, Detail: detail})
	if len(d.Audit) > maxAudit {
		d.Audit = d.Audit[len(d.Audit)-maxAudit:]
	}
}

// Log records an audit event. Never put secret values in detail.
func (d *Data) Log(action, detail string) { d.addAudit(action, detail) }

func checkName(kind, s string) error {
	if !nameRe.MatchString(s) {
		return fmt.Errorf("%s inválido %q (use letras, números, espaço, . _ -; até 64 caracteres)", kind, s)
	}
	return nil
}

// Project returns an existing project or an error.
func (d *Data) Project(name string) (*Project, error) {
	p, ok := d.Projects[name]
	if !ok {
		return nil, fmt.Errorf("projeto %q não existe", name)
	}
	return p, nil
}

// EnsureProject creates the project if needed.
func (d *Data) EnsureProject(name string) (*Project, error) {
	if p, ok := d.Projects[name]; ok {
		return p, nil
	}
	if err := checkName("projeto", name); err != nil {
		return nil, err
	}
	p := &Project{Envs: map[string]*Env{}, Secrets: map[string]*Secret{}}
	d.Projects[name] = p
	d.addAudit("project.create", name)
	return p, nil
}

// EnsureEnv creates the project/env pair if needed.
func (d *Data) EnsureEnv(project, env string) (*Env, error) {
	p, err := d.EnsureProject(project)
	if err != nil {
		return nil, err
	}
	if e, ok := p.Envs[env]; ok {
		return e, nil
	}
	if err := checkName("ambiente", env); err != nil {
		return nil, err
	}
	e := &Env{Vars: map[string]*Secret{}}
	p.Envs[env] = e
	d.addAudit("env.create", project+"/"+env)
	return e, nil
}

// Env returns an existing environment or an error.
func (d *Data) Env(project, env string) (*Env, error) {
	p, err := d.Project(project)
	if err != nil {
		return nil, err
	}
	e, ok := p.Envs[env]
	if !ok {
		return nil, fmt.Errorf("ambiente %q não existe em %q", env, project)
	}
	return e, nil
}

func setSecret(m map[string]*Secret, name, value string) bool {
	now := time.Now().UTC()
	if s, ok := m[name]; ok {
		if s.Value == value {
			return false
		}
		s.History = append(s.History, HistoryEntry{Value: s.Value, At: s.UpdatedAt})
		if len(s.History) > maxHistory {
			s.History = s.History[len(s.History)-maxHistory:]
		}
		s.Value, s.UpdatedAt = value, now
		return true
	}
	m[name] = &Secret{Value: value, UpdatedAt: now}
	return true
}

// SetVar sets an environment variable, creating project/env as needed.
func (d *Data) SetVar(project, env, key, value string) error {
	if !keyRe.MatchString(key) {
		return fmt.Errorf("nome de variável inválido %q", key)
	}
	e, err := d.EnsureEnv(project, env)
	if err != nil {
		return err
	}
	if setSecret(e.Vars, key, value) {
		d.addAudit("var.set", project+"/"+env+" "+key)
	}
	return nil
}

func (d *Data) GetVar(project, env, key string) (*Secret, error) {
	e, err := d.Env(project, env)
	if err != nil {
		return nil, err
	}
	s, ok := e.Vars[key]
	if !ok {
		return nil, fmt.Errorf("variável %q não existe em %s/%s", key, project, env)
	}
	return s, nil
}

func (d *Data) DeleteVar(project, env, key string) error {
	e, err := d.Env(project, env)
	if err != nil {
		return err
	}
	if _, ok := e.Vars[key]; !ok {
		return fmt.Errorf("variável %q não existe", key)
	}
	delete(e.Vars, key)
	d.addAudit("var.delete", project+"/"+env+" "+key)
	return nil
}

// SetSecret stores a free-form project secret (token, PEM, note...).
func (d *Data) SetSecret(project, name, value string) error {
	if err := checkName("segredo", name); err != nil {
		return err
	}
	p, err := d.EnsureProject(project)
	if err != nil {
		return err
	}
	if setSecret(p.Secrets, name, value) {
		d.addAudit("secret.set", project+" "+name)
	}
	return nil
}

func (d *Data) GetSecret(project, name string) (*Secret, error) {
	p, err := d.Project(project)
	if err != nil {
		return nil, err
	}
	s, ok := p.Secrets[name]
	if !ok {
		return nil, fmt.Errorf("segredo %q não existe em %q", name, project)
	}
	return s, nil
}

func (d *Data) DeleteSecret(project, name string) error {
	p, err := d.Project(project)
	if err != nil {
		return err
	}
	if _, ok := p.Secrets[name]; !ok {
		return fmt.Errorf("segredo %q não existe", name)
	}
	delete(p.Secrets, name)
	d.addAudit("secret.delete", project+" "+name)
	return nil
}

// DeleteEnv removes an environment; empty env name removes the whole project.
func (d *Data) DeleteEnv(project, env string) error {
	p, err := d.Project(project)
	if err != nil {
		return err
	}
	if env == "" {
		delete(d.Projects, project)
		d.addAudit("project.delete", project)
		return nil
	}
	if _, ok := p.Envs[env]; !ok {
		return fmt.Errorf("ambiente %q não existe", env)
	}
	delete(p.Envs, env)
	d.addAudit("env.delete", project+"/"+env)
	return nil
}

// SortedKeys returns the map keys in alphabetical order.
func SortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ParseDotenv parses KEY=VALUE lines (supports export, quotes, comments).
func ParseDotenv(text string) (map[string]string, error) {
	out := map[string]string{}
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("linha %d inválida (esperado CHAVE=valor)", i+1)
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !keyRe.MatchString(k) {
			return nil, fmt.Errorf("linha %d: nome de variável inválido %q", i+1, k)
		}
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"') {
			v = strings.NewReplacer(`\n`, "\n", `\"`, `"`, `\\`, `\`).Replace(v[1 : len(v)-1])
		} else if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
			v = v[1 : len(v)-1]
		} else if j := strings.Index(v, " #"); j >= 0 {
			v = strings.TrimSpace(v[:j])
		}
		out[k] = v
	}
	return out, nil
}

// FormatDotenv renders variables as a .env file (sorted, quoted when needed).
func FormatDotenv(vars map[string]string) string {
	var b strings.Builder
	for _, k := range SortedKeys(vars) {
		v := vars[k]
		if strings.ContainsAny(v, " \n\"'#\\$`") || v == "" {
			v = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(v) + `"`
		}
		b.WriteString(k + "=" + v + "\n")
	}
	return b.String()
}

// GeneratePassword returns a cryptographically random password.
func GeneratePassword(length int, symbols bool) (string, error) {
	if length < 8 || length > 256 {
		return "", errors.New("tamanho deve ficar entre 8 e 256")
	}
	alphabet := "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	if symbols {
		alphabet += "!@#$%^&*()-_=+[]{}:,.?"
	}
	out := make([]byte, length)
	max := big.NewInt(int64(len(alphabet)))
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = alphabet[n.Int64()]
	}
	return string(out), nil
}

// SetRenderKey adds or replaces the Render API key stored under label.
func (d *Data) SetRenderKey(label, key string) error {
	label, key = strings.TrimSpace(label), strings.TrimSpace(key)
	if err := checkName("rótulo", label); err != nil {
		return err
	}
	if key == "" {
		return errors.New("a API key está vazia")
	}
	for i := range d.Settings.RenderKeys {
		if d.Settings.RenderKeys[i].Label == label {
			d.Settings.RenderKeys[i].Key = key
			d.addAudit("render.key", "atualizada: "+label)
			return nil
		}
	}
	d.Settings.RenderKeys = append(d.Settings.RenderKeys, RenderKey{Label: label, Key: key})
	d.addAudit("render.key", "adicionada: "+label)
	return nil
}

func (d *Data) DeleteRenderKey(label string) error {
	for i, k := range d.Settings.RenderKeys {
		if k.Label == label {
			d.Settings.RenderKeys = append(d.Settings.RenderKeys[:i], d.Settings.RenderKeys[i+1:]...)
			d.addAudit("render.key", "removida: "+label)
			return nil
		}
	}
	return fmt.Errorf("key %q não existe", label)
}

// RenderKeyFor returns the key for label; an empty label means the first key.
func (d *Data) RenderKeyFor(label string) (string, error) {
	for _, k := range d.Settings.RenderKeys {
		if label == "" || k.Label == label {
			return k.Key, nil
		}
	}
	return "", errors.New("API key do Render não configurada")
}
