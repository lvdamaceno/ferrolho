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

	"github.com/lvdamaceno/ferrolho/internal/share"
)

const (
	maxHistory = 10
	maxAudit   = 500
	maxEgress  = 500
)

// Project/environment/secret names may contain any letter or digit (accents included).
var nameRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}._ -]{0,63}$`)
var keyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,127}$`)

// Data is the decrypted content of the vault.
type Data struct {
	Projects   map[string]*Project `json:"projects"`
	Settings   Settings            `json:"settings"`
	Audit      []AuditEntry        `json:"audit"`
	Egress     []EgressEntry       `json:"egress,omitempty"` // operações que falaram com a internet (só campos fixos)
	Trash      []TrashItem         `json:"trash,omitempty"`
	Categories []Category          `json:"categories,omitempty"`
}

// RenderKey is one Render API key. Render keys are scoped to a single
// workspace, so users with several workspaces keep one key per workspace.
type RenderKey struct {
	Label string `json:"label"`
	Key   string `json:"key"`
}

type Settings struct {
	RenderAPIKey string                   `json:"render_api_key,omitempty"` // legacy single key, migrated to RenderKeys
	RenderKeys   []RenderKey              `json:"render_keys,omitempty"`
	Connectors   map[string]*ConnectorCfg `json:"connectors,omitempty"` // hosting connectors (everything except Render keys above)
	Backup       BackupSettings           `json:"backup,omitempty"`
	ShareKey     []byte                   `json:"share_key,omitempty"`  // X25519 private key for receiving sealed secrets
	Extensions   []ExtPair                `json:"extensions,omitempty"` // paired browser extensions
	// LastSeenVersion é a última versão do app cujas novidades já foram mostradas.
	LastSeenVersion string `json:"last_seen_version,omitempty"`
}

// ConnectorCfg is the user's choice for one hosting connector: whether it is
// active, and the API tokens (one per account/workspace) it may use.
type ConnectorCfg struct {
	Enabled  bool               `json:"enabled"`
	Accounts []ConnectorAccount `json:"accounts,omitempty"`
}

type ConnectorAccount struct {
	Label string `json:"label"`
	Token string `json:"token"`
}

// Link ties an environment to a service on a hosting connector.
type Link struct {
	Connector string `json:"connector"`
	ServiceID string `json:"service_id"`
	Account   string `json:"account"`   // label of the stored token that reaches it
	Name      string `json:"name"`      // display name of the remote service
	Workspace string `json:"workspace"` // remote account/team
}

type Project struct {
	Group string `json:"group,omitempty"` // parent folder in the UI, e.g. the Render workspace
	// Ungrouped keeps a project out of any workspace even when one could be inferred
	// from its Render links (see Workspace).
	Ungrouped bool               `json:"ungrouped,omitempty"`
	Envs      map[string]*Env    `json:"envs"`
	Secrets   map[string]*Secret `json:"secrets"` // free-form: tokens, keys, notes, PEMs
	Notes     string             `json:"notes,omitempty"`
}

type Env struct {
	Vars            map[string]*Secret `json:"vars"`
	RenderServiceID string             `json:"render_service_id,omitempty"`
	RenderWorkspace string             `json:"render_workspace,omitempty"` // display name of the Render workspace
	RenderKeyLabel  string             `json:"render_key_label,omitempty"` // which stored API key reaches this service
	Link            *Link              `json:"link,omitempty"`             // non-Render connector link
}

type Secret struct {
	Value     string         `json:"value"`
	UpdatedAt time.Time      `json:"updated_at"`
	History   []HistoryEntry `json:"history,omitempty"`

	// Item metadata (all optional).
	Kind        string       `json:"kind,omitempty"` // "", login, card, identity, ssh, license, note
	Fields      []Field      `json:"fields,omitempty"`
	Tags        []string     `json:"tags,omitempty"`
	Favorite    bool         `json:"favorite,omitempty"`
	Category    string       `json:"category,omitempty"`    // password category (E-mail, Social...), see Data.Categories
	TOTP        string       `json:"totp,omitempty"`        // base32 seed or otpauth:// URI
	RotateDays  int          `json:"rotate_days,omitempty"` // remind to change every N days
	ExpiresAt   *time.Time   `json:"expires_at,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	// Códigos de recuperação de 2FA (uso único) deste item. Nunca saem pela árvore, pela revelação do
	// item nem pela auditoria: só por Data.NextBackupCode, uma ação explícita e que exige reautenticação.
	BackupCodes []BackupCode `json:"backup_codes,omitempty"`
}

// Field is an extra named value on an item (username, URL, card expiry...).
type Field struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Secret bool   `json:"secret,omitempty"` // hide in the UI until revealed
}

// Attachment is a small file kept inside the vault.
type Attachment struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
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
	d.purgeOldTrash(time.Now())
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

// EgressEntry é uma operação que contatou um serviço externo. Só campos fixos: nada de valores,
// tokens, hashes, URLs nem mensagens de erro entra aqui.
type EgressEntry struct {
	At        time.Time `json:"at"`
	Service   string    `json:"service"`   // id do catálogo (web/egress.go)
	Action    string    `json:"action"`    // list, diff, pull, push, import, check, download
	Initiator string    `json:"initiator"` // quem iniciou: "user" (clique no app) ou "extension"
	OK        bool      `json:"ok"`
}

// LogEgress registra uma operação externa. Quem chama só passa constantes do código.
func (d *Data) LogEgress(service, action, initiator string, ok bool) {
	d.Egress = append(d.Egress, EgressEntry{At: time.Now().UTC(), Service: service, Action: action, Initiator: initiator, OK: ok})
	if len(d.Egress) > maxEgress {
		d.Egress = d.Egress[len(d.Egress)-maxEgress:]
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
	d.toTrash(TrashItem{Kind: "var", Project: project, Env: env, Name: key, Secret: e.Vars[key]})
	delete(e.Vars, key)
	d.addAudit("var.delete", project+"/"+env+" "+key)
	return nil
}

// ShareAddress returns the vault's receive address, creating the keypair on first use.
func (d *Data) ShareAddress() (string, error) {
	if len(d.Settings.ShareKey) != 32 {
		k, err := share.NewKey()
		if err != nil {
			return "", err
		}
		d.Settings.ShareKey = k
		d.addAudit("share.address", "endereço de recebimento criado")
	}
	return share.Address(d.Settings.ShareKey)
}

// ErrReceiveCollision: já existe um item com esse nome no destino (ou ele mudou desde a pré-visualização).
// Receber nunca substitui nada sem autorização explícita (ReceiveOpts).
var ErrReceiveCollision = errors.New("já existe um item com esse nome no destino")

// ReceivePreview descreve onde uma mensagem cifrada seria gravada, sem gravar nada e sem expor o valor.
// A autoria NÃO é verificada: qualquer pessoa com o endereço público do destinatário pode ter criado a mensagem.
type ReceivePreview struct {
	SenderName string    `json:"sender_name"` // nome sugerido pelo remetente (não verificado)
	At         time.Time `json:"at"`
	HasNote    bool      `json:"has_note"`
	Project    string    `json:"project"`
	Env        string    `json:"env,omitempty"`
	Name       string    `json:"name"` // nome final no destino
	Kind       string    `json:"kind"` // "secret" ou "var"
	NewProject bool      `json:"new_project"`
	Exists     bool      `json:"exists"`
	// ReplaceToken identifica a versão atual do item que seria substituído (vazio se não existe). Quem autoriza a
	// substituição devolve o token; se o item mudou nesse meio tempo, a gravação é recusada.
	ReplaceToken string `json:"replace_token,omitempty"`
}

// ReceiveOpts controla a substituição. Sem nenhuma opção, colisão é erro.
type ReceiveOpts struct {
	ReplaceAt string // token de ReceivePreview: substitui só se o item ainda for exatamente aquele
	Replace   bool   // substitui o que estiver lá (uso explícito, ex.: --overwrite na CLI)
}

func (d *Data) planReceive(text, project, envName, nameOverride string) (*share.Payload, *ReceivePreview, string, error) {
	if len(d.Settings.ShareKey) != 32 {
		return nil, nil, "", errors.New("você ainda não tem um endereço de recebimento")
	}
	p, err := share.Open(d.Settings.ShareKey, text)
	if err != nil {
		return nil, nil, "", err
	}
	name := strings.TrimSpace(nameOverride)
	if name == "" {
		name = p.Name
	}
	pv := &ReceivePreview{SenderName: p.Name, At: p.At, HasNote: p.Note != "", Project: project, Env: envName}
	pv.NewProject = d.Projects[project] == nil
	var cur *Secret
	if envName != "" {
		name = strings.ToUpper(strings.NewReplacer("-", "_", " ", "_", ".", "_").Replace(name))
		if !keyRe.MatchString(name) {
			return nil, nil, "", fmt.Errorf("nome de variável inválido %q", name)
		}
		pv.Kind = "var"
		if pr := d.Projects[project]; pr != nil && pr.Envs[envName] != nil {
			cur = pr.Envs[envName].Vars[name]
		}
	} else {
		name = safeSecretName(name)
		if err := checkName("segredo", name); err != nil {
			return nil, nil, "", err
		}
		pv.Kind = "secret"
		if pr := d.Projects[project]; pr != nil {
			cur = pr.Secrets[name]
		}
	}
	pv.Name = name
	if cur != nil {
		pv.Exists, pv.ReplaceToken = true, cur.UpdatedAt.UTC().Format(time.RFC3339Nano)
	}
	return p, pv, name, nil
}

// PreviewSealed abre a mensagem e diz onde seria gravada, sem gravar.
func (d *Data) PreviewSealed(text, project, envName, nameOverride string) (*ReceivePreview, error) {
	_, pv, _, err := d.planReceive(text, project, envName, nameOverride)
	return pv, err
}

// ReceiveSealed opens a sealed secret and stores it as a project secret (or, if envName is set, as a variable).
// A colisão é revalidada aqui, no momento da escrita (dentro da mesma atualização do cofre): se o nome já existe e a
// substituição não foi autorizada para exatamente a versão atual, devolve ErrReceiveCollision e não grava nada.
func (d *Data) ReceiveSealed(text, project, envName, nameOverride string, opt ReceiveOpts) (*share.Payload, string, error) {
	p, pv, name, err := d.planReceive(text, project, envName, nameOverride)
	if err != nil {
		return nil, "", err
	}
	switch {
	case pv.Exists && !opt.Replace && opt.ReplaceAt != pv.ReplaceToken:
		return nil, "", fmt.Errorf("%w (%q em %q): renomeie ou autorize a substituição", ErrReceiveCollision, name, project)
	case !pv.Exists && opt.ReplaceAt != "":
		return nil, "", fmt.Errorf("%w: o item mudou desde a pré-visualização", ErrReceiveCollision)
	}
	if envName != "" {
		if err := d.SetVar(project, envName, name, p.Value); err != nil {
			return nil, "", err
		}
		d.addAudit("share.receive", project+"/"+envName)
		return p, name, nil
	}
	if err := d.SetSecret(project, name, p.Value); err != nil {
		return nil, "", err
	}
	d.addAudit("share.receive", project+" "+name)
	return p, name, nil
}

func safeSecretName(s string) string {
	s = strings.TrimLeft(regexp.MustCompile(`[^\p{L}\p{N}._ -]`).ReplaceAllString(s, "-"), " ._-")
	if r := []rune(s); len(r) > 64 {
		s = strings.TrimRight(string(r[:64]), " ._-")
	}
	if s == "" {
		return "segredo-recebido"
	}
	return s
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
	d.toTrash(TrashItem{Kind: "secret", Project: project, Name: name, Secret: p.Secrets[name]})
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
		d.toTrash(TrashItem{Kind: "project", Project: project, ProjData: p})
		delete(d.Projects, project)
		d.addAudit("project.delete", project)
		return nil
	}
	if _, ok := p.Envs[env]; !ok {
		return fmt.Errorf("ambiente %q não existe", env)
	}
	d.toTrash(TrashItem{Kind: "env", Project: project, Env: env, EnvData: p.Envs[env], Group: p.Group})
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

// ConnectorEnabled reports whether the user turned the connector on.
// Render is on by default when it has keys (backward compatible).
func (d *Data) ConnectorEnabled(id string) bool {
	if c, ok := d.Settings.Connectors[id]; ok {
		return c.Enabled
	}
	return id == "render" && len(d.Settings.RenderKeys) > 0
}

func (d *Data) SetConnectorEnabled(id string, on bool) {
	if d.Settings.Connectors == nil {
		d.Settings.Connectors = map[string]*ConnectorCfg{}
	}
	c := d.Settings.Connectors[id]
	if c == nil {
		c = &ConnectorCfg{}
		d.Settings.Connectors[id] = c
	}
	if c.Enabled != on {
		c.Enabled = on
		if on {
			d.addAudit("connector.enable", id)
		} else {
			d.addAudit("connector.disable", id)
		}
	}
}

// SetConnectorAccount adds or replaces the token stored under label.
func (d *Data) SetConnectorAccount(id, label, token string) error {
	label, token = strings.TrimSpace(label), strings.TrimSpace(token)
	if err := checkName("rótulo", label); err != nil {
		return err
	}
	if token == "" {
		return errors.New("o token está vazio")
	}
	d.SetConnectorEnabled(id, d.ConnectorEnabled(id)) // ensure entry exists
	c := d.Settings.Connectors[id]
	for i := range c.Accounts {
		if c.Accounts[i].Label == label {
			c.Accounts[i].Token = token
			d.addAudit("connector.token", id+" atualizado: "+label)
			return nil
		}
	}
	c.Accounts = append(c.Accounts, ConnectorAccount{Label: label, Token: token})
	d.addAudit("connector.token", id+" adicionado: "+label)
	return nil
}

func (d *Data) DeleteConnectorAccount(id, label string) error {
	c := d.Settings.Connectors[id]
	if c != nil {
		for i, a := range c.Accounts {
			if a.Label == label {
				c.Accounts = append(c.Accounts[:i], c.Accounts[i+1:]...)
				d.addAudit("connector.token", id+" removido: "+label)
				return nil
			}
		}
	}
	return errors.New("conta não encontrada")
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

// ExtPair is a browser extension the user paired with this vault. Only a hash of
// its token is kept, together with the extension origin it must come from.
type ExtPair struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Origin    string    `json:"origin"`     // chrome-extension://<id> or moz-extension://<uuid>
	TokenHash string    `json:"token_hash"` // hex SHA-256 of the bearer token
	CreatedAt time.Time `json:"created_at"`
	// LastUse é o último uso autenticado, gravado no máximo uma vez por hora (vazio = nunca usada).
	LastUse time.Time `json:"last_use,omitempty"`
}
