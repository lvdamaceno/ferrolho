package web

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/breach"
	"github.com/lvdamaceno/ferrolho/internal/importers"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/winhello"
)

func (s *Server) registerExtras(mux *http.ServeMux) {
	mux.HandleFunc("/api/vaults/select", s.selectVault)
	mux.HandleFunc("/api/unlock-recovery", s.unlockRecovery)
	mux.HandleFunc("/api/recovery/combine", s.recoveryCombine)
	mux.HandleFunc("/api/meta", s.auth(s.meta))
	mux.HandleFunc("/api/totp", s.auth(s.totp))
	mux.HandleFunc("/api/attachment", s.auth(s.attachment))
	mux.HandleFunc("/api/trash", s.auth(s.trash))
	mux.HandleFunc("/api/health", s.auth(s.health))
	mux.HandleFunc("/api/health/breach", s.auth(s.egress(egHIBP, "check", s.healthBreach)))
	mux.HandleFunc("/api/import-manager", s.auth(s.importManager))
	mux.HandleFunc("/api/backups", s.auth(s.backups))
	mux.HandleFunc("/api/security", s.auth(s.security))
	mux.HandleFunc("/api/vaults/handover", s.auth(s.handover))
	mux.HandleFunc("/api/workspace", s.auth(s.workspace))
	mux.HandleFunc("/api/categories", s.auth(s.categories))
	mux.HandleFunc("/api/project/move", s.auth(s.moveProject))
}

// ---------- multiple vaults ----------

var vaultNameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// vaultNames lists vault files that sit next to the current one.
func (s *Server) vaultNames() []string {
	ents, _ := os.ReadDir(filepath.Dir(s.Path))
	out := []string{}
	for _, e := range ents {
		if n := e.Name(); !e.IsDir() && strings.HasSuffix(n, ".db") && !strings.Contains(n, ".bak") {
			out = append(out, strings.TrimSuffix(n, ".db"))
		}
	}
	sort.Strings(out)
	return out
}

// selectVault switches to (or prepares to create) another vault; the current one is locked.
func (s *Server) selectVault(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name string }
	if r.Method != "POST" || readJSON(r, &in) != nil || !vaultNameRe.MatchString(in.Name) {
		jsonErr(w, 400, "nome inválido (use letras, números, - e _)")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.v != nil {
		s.v.Lock()
		s.v = nil
	}
	s.session, s.reauthUntil = "", time.Time{}
	s.Path = filepath.Join(filepath.Dir(s.Path), in.Name+".db")
	writeJSON(w, map[string]bool{"ok": true})
}

// ---------- recovery ----------

func (s *Server) unlockRecovery(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key         string
		NewPassword string `json:"new_password"`
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if wait := time.Until(s.nextTry); wait > 0 {
		jsonErr(w, 429, fmt.Sprintf("muitas tentativas; aguarde %ds", int(wait.Seconds())+1))
		return
	}
	v, err := vault.OpenWithRecovery(s.Path, in.Key)
	if err != nil {
		s.fails++
		s.nextTry = time.Now().Add(time.Duration(1<<min(s.fails, 6)) * time.Second)
		jsonErr(w, 401, err.Error())
		return
	}
	if err := v.ChangePassword(in.NewPassword, s.KDF); err != nil { // forces a fresh, strong password
		v.Lock()
		jsonErr(w, 400, err.Error())
		return
	}
	s.forgetQuickUnlock() // stored passwords of Windows Hello / security keys no longer match
	if v.HasKeyFile() {   // the lost key file is replaced by "none"; re-enable from Security if wanted
		if err := v.SetKeyFile(in.NewPassword, nil); err != nil {
			v.Lock()
			jsonErr(w, 400, err.Error())
			return
		}
	}
	s.startSession(w, v)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) recoveryCombine(w http.ResponseWriter, r *http.Request) {
	var in struct{ Shares []string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	key, err := vault.CombineRecovery(in.Shares)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]string{"key": key})
}

// ---------- item metadata ----------

type itemRef struct{ Project, Env, Key string }

func (s *Server) meta(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		itemRef
		Meta vault.MetaUpdate
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error { return d.SetMeta(in.Project, in.Env, in.Key, in.Meta) }))
}

func (s *Server) totp(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if s.needReauth(w) {
		return
	}
	q := r.URL.Query()
	var seed string
	err := v.View(func(d *vault.Data) error {
		it, err := d.Item(q.Get("project"), q.Get("env"), q.Get("key"))
		if err != nil {
			return err
		}
		seed = it.TOTP
		return nil
	})
	if err != nil || seed == "" {
		jsonErr(w, 404, "item sem TOTP")
		return
	}
	code, left, err := vault.TOTPCode(seed, time.Now())
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"code": code, "remaining": left})
}

func (s *Server) attachment(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	switch r.Method {
	case "GET":
		if s.needReauth(w) {
			return
		}
		q := r.URL.Query()
		var data []byte
		err := v.View(func(d *vault.Data) error {
			it, err := d.Item(q.Get("project"), q.Get("env"), q.Get("key"))
			if err != nil {
				return err
			}
			for _, a := range it.Attachments {
				if a.Name == q.Get("name") {
					data = append([]byte(nil), a.Data...)
					return nil
				}
			}
			return fmt.Errorf("anexo não encontrado")
		})
		if err != nil {
			jsonErr(w, 404, err.Error())
			return
		}
		writeJSON(w, map[string]string{"data": base64.StdEncoding.EncodeToString(data)})
	case "POST":
		var in struct {
			itemRef
			Name string
			Data []byte
		}
		if readJSON(r, &in) != nil {
			jsonErr(w, 400, "requisição inválida")
			return
		}
		respond(w, v.Update(func(d *vault.Data) error { return d.AddAttachment(in.Project, in.Env, in.Key, in.Name, in.Data) }))
	case "DELETE":
		var in struct {
			itemRef
			Name string
		}
		if readJSON(r, &in) != nil {
			jsonErr(w, 400, "requisição inválida")
			return
		}
		respond(w, v.Update(func(d *vault.Data) error { return d.RemoveAttachment(in.Project, in.Env, in.Key, in.Name) }))
	default:
		jsonErr(w, 405, "método não permitido")
	}
}

// ---------- trash ----------

func (s *Server) trash(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method == "GET" {
		type row struct {
			ID        string    `json:"id"`
			Kind      string    `json:"kind"`
			Project   string    `json:"project"`
			Env       string    `json:"env"`
			Name      string    `json:"name"`
			DeletedAt time.Time `json:"deleted_at"`
		}
		out := []row{}
		_ = v.View(func(d *vault.Data) error {
			for i := len(d.Trash) - 1; i >= 0; i-- {
				t := d.Trash[i]
				out = append(out, row{t.ID, t.Kind, t.Project, t.Env, t.Name, t.DeletedAt})
			}
			return nil
		})
		writeJSON(w, out)
		return
	}
	var in struct{ Action, ID string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	// Apagar de vez é irreversível: só no computador. Pelo celular dá para restaurar, não destruir.
	if (in.Action == "purge" || in.Action == "empty") && s.restricted(r) {
		jsonErr(w, http.StatusForbidden, "apagar definitivamente só é possível no computador")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error {
		switch in.Action {
		case "restore":
			return d.RestoreTrash(in.ID)
		case "purge":
			return d.PurgeTrash(in.ID)
		case "empty":
			d.EmptyTrash()
			return nil
		}
		return fmt.Errorf("ação desconhecida")
	}))
}

// ---------- health & breaches ----------

func (s *Server) health(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var h vault.Health
	_ = v.View(func(d *vault.Data) error { h = d.Health(time.Now()); return nil })
	writeJSON(w, h)
}

// healthBreach checks login passwords against Have I Been Pwned (k-anonymity).
// It only runs on an explicit POST from the user.
func (s *Server) healthBreach(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	type target struct {
		ref   vault.ItemRef
		value string
	}
	var targets []target
	_ = v.View(func(d *vault.Data) error {
		for _, pn := range vault.SortedKeys(d.Projects) {
			p := d.Projects[pn]
			for _, k := range vault.SortedKeys(p.Secrets) {
				if it := p.Secrets[k]; it.Kind == "login" && it.Value != "" && len(targets) < 300 {
					targets = append(targets, target{vault.ItemRef{Project: pn, Name: k, Kind: "login"}, it.Value})
				}
			}
		}
		return nil
	})
	if len(targets) > 0 {
		markEgress(r, egHIBP)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	found, failed := []vault.ItemRef{}, 0
	for _, t := range targets {
		n, err := breach.Count(ctx, t.value)
		if err != nil {
			if failed++; failed >= 3 {
				jsonErr(w, 502, err.Error())
				return
			}
			continue
		}
		if n > 0 {
			t.ref.Detail = fmt.Sprint(n)
			found = append(found, t.ref)
		}
	}
	for i := range targets { // best effort: drop plaintext references
		targets[i].value = ""
	}
	_ = v.Update(func(d *vault.Data) error {
		d.Log("health.breach", fmt.Sprintf("%d verificados, %d vazados", len(targets), len(found)))
		return nil
	})
	writeJSON(w, map[string]any{"checked": len(targets), "found": found})
}

// ---------- import from other managers ----------

func (s *Server) importManager(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Format, Text, Project, Category string
		DryRun                          bool   `json:"dry_run"`
		OnDuplicate                     string `json:"on_duplicate"`
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	items, err := importers.Parse(in.Format, []byte(in.Text))
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	opt := vault.ImportOptions{DefaultProject: in.Project, Category: in.Category, OnDuplicate: in.OnDuplicate, DryRun: in.DryRun}
	var rep vault.ImportReport
	run := func(d *vault.Data) (err error) { rep, err = d.ImportWith(items, opt); return }
	if in.DryRun {
		err = v.View(run)
	} else {
		err = v.Update(run)
	}
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	type conflict struct {
		Project  string `json:"project"`
		Existing string `json:"existing"`
		Site     string `json:"site"`
		User     string `json:"user"`
	}
	list := []conflict{}
	for _, c := range rep.List {
		list = append(list, conflict{c.Project, c.Existing, c.Site, c.User})
	}
	writeJSON(w, map[string]any{
		"found": len(items), "new": rep.New, "identical": rep.Identical, "conflicts": rep.Conflicts,
		"added": rep.New + rep.Added, "kept": rep.Added, "skipped": rep.Skipped + rep.Identical, "updated": rep.Updated,
		"dry_run": in.DryRun, "list": list,
	})
}

// ---------- backups ----------

func (s *Server) backups(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	switch r.Method {
	case "GET":
		var cfg vault.BackupSettings
		_ = v.View(func(d *vault.Data) error { cfg = d.Settings.Backup; return nil })
		files := []map[string]any{}
		list, _ := vault.ListBackups(v.Path())
		for _, f := range list {
			if fi, err := os.Stat(f); err == nil {
				files = append(files, map[string]any{"name": filepath.Base(f), "at": fi.ModTime(), "size": fi.Size()})
			}
		}
		writeJSON(w, map[string]any{"settings": cfg, "dir": vault.BackupDir(v.Path()), "files": files})
	case "POST":
		var in struct {
			Action        string
			Disabled      bool
			Keep          int
			IntervalHours int `json:"interval_hours"`
			Name          string
			Password      string
			Keyfile       []byte
			Recovery      string
			Query         string
		}
		if readJSON(r, &in) != nil {
			jsonErr(w, 400, "requisição inválida")
			return
		}
		switch in.Action {
		case "now":
			p, err := v.BackupNow(time.Now())
			if err != nil {
				jsonErr(w, 500, err.Error())
				return
			}
			writeJSON(w, map[string]string{"file": filepath.Base(p)})
		case "settings":
			respond(w, v.Update(func(d *vault.Data) error {
				if in.Keep < 0 || in.Keep > 365 || in.IntervalHours < 0 || in.IntervalHours > 24*365 {
					return fmt.Errorf("valores inválidos")
				}
				d.Settings.Backup = vault.BackupSettings{Disabled: in.Disabled, Keep: in.Keep, IntervalHours: in.IntervalHours}
				return nil
			}))
		case "inspect": // o que o backup exige (só lê o cabeçalho)
			if !vault.OwnsBackup(v.Path(), in.Name) {
				jsonErr(w, 400, "nome inválido")
				return
			}
			kf, rec, err := vault.BackupFileInfo(filepath.Join(vault.BackupDir(v.Path()), in.Name))
			if err != nil {
				jsonErr(w, 400, err.Error())
				return
			}
			writeJSON(w, map[string]bool{"keyfile": kf, "recovery": rec})
		case "rehearse": // ensaio de recuperação: abre só em memória, não grava nada
			if !vault.OwnsBackup(v.Path(), in.Name) {
				jsonErr(w, 400, "nome inválido")
				return
			}
			res, err := vault.RehearseBackup(filepath.Join(vault.BackupDir(v.Path()), in.Name),
				vault.RehearsalCreds{Password: in.Password, KeyFile: in.Keyfile, RecoveryKey: in.Recovery}, in.Query)
			if err != nil {
				jsonErr(w, 400, err.Error())
				return
			}
			writeJSON(w, res)
		case "verify":
			if !vault.OwnsBackup(v.Path(), in.Name) {
				jsonErr(w, 400, "nome inválido")
				return
			}
			n, err := vault.VerifyBackup(filepath.Join(vault.BackupDir(v.Path()), in.Name), in.Password, in.Keyfile)
			if err != nil {
				jsonErr(w, 400, err.Error())
				return
			}
			writeJSON(w, map[string]int{"projects": n})
		default:
			jsonErr(w, 400, "ação desconhecida")
		}
	default:
		jsonErr(w, 405, "método não permitido")
	}
}

// ---------- security: key file & recovery ----------

func (s *Server) security(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method == "GET" {
		writeJSON(w, map[string]bool{"keyfile": v.HasKeyFile(), "recovery": v.HasRecovery(), "hello": winhello.Enabled(s.Path), "hello_ok": winhello.Supported(), "fido": fidoEnabled(s.Path)})
		return
	}
	var in struct {
		Action   string
		Password string
		Keyfile  []byte // the new key file (keyfile-set)
		Current  []byte // the current key file, if the vault already requires one
		Key      string
		N, K     int
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	switch in.Action {
	case "keyfile-new": // generate a random key file for the browser to download
		kf, err := vault.NewKeyFile()
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]string{"keyfile": base64.StdEncoding.EncodeToString(kf)})
	case "keyfile-set", "keyfile-off":
		if s.needReauth(w) {
			return
		}
		var kf []byte
		if in.Action == "keyfile-set" {
			kf = in.Keyfile
			if len(kf) == 0 {
				jsonErr(w, 400, "arquivo-chave vazio")
				return
			}
		}
		// the password is required to derive the new key; verify it first
		chk, err := vault.OpenWithKeyFile(s.Path, in.Password, in.Current)
		if err != nil {
			jsonErr(w, 401, err.Error())
			return
		}
		chk.Lock()
		respond(w, v.SetKeyFile(in.Password, kf))
	case "recovery-create":
		if s.needReauth(w) {
			return
		}
		key, err := v.CreateRecovery()
		if err != nil {
			jsonErr(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]string{"key": key})
	case "recovery-remove":
		respond(w, v.RemoveRecovery())
	case "recovery-split":
		shares, err := vault.SplitRecovery(in.Key, in.N, in.K)
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"shares": shares})
	default:
		jsonErr(w, 400, "ação desconhecida")
	}
}

// ---------- vault handover ----------

// handover builds a separate copy of the open vault, protected by a NEW password
// chosen for the person receiving it, and returns it for download. The open
// vault, its password, key file and recovery key are not touched.
func (s *Server) handover(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Password       string
		DropHistory    bool
		DropAudit      bool
		DropTrash      bool
		DropConnectors bool
		Project        string // only this project
		Category       string // only the logins of this password category
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	if s.needReauth(w) {
		return
	}
	dir, err := os.MkdirTemp("", "ferrolho-entrega-")
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	defer os.RemoveAll(dir)
	dst := filepath.Join(dir, "entrega.db")
	opt := vault.HandoverOptions{DropHistory: in.DropHistory, DropAudit: in.DropAudit, DropTrash: in.DropTrash, DropConnectors: in.DropConnectors, Category: in.Category}
	if in.Project != "" {
		opt.Projects = []string{in.Project}
	}
	if err := v.WriteHandoverCopy(dst, in.Password, opt, s.KDF); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	raw, err := os.ReadFile(dst)
	if err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	name := strings.TrimSuffix(filepath.Base(v.Path()), ".db") + "-entrega.db"
	writeJSON(w, map[string]string{"name": name, "data": base64.StdEncoding.EncodeToString(raw)})
}

// workspace renames, dissolves or deletes a workspace (a label shared by projects).
func (s *Server) workspace(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Action, Name, To string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	var n int
	err := v.Update(func(d *vault.Data) error {
		var e error
		switch in.Action {
		case "rename":
			n, e = d.RenameWorkspace(in.Name, in.To)
		case "ungroup":
			n, e = d.UngroupWorkspace(in.Name)
		case "delete":
			n, e = d.DeleteWorkspace(in.Name)
		default:
			e = errors.New("ação inválida")
		}
		return e
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "projects": n})
}

// moveProject changes the workspace a project is shown under.
func (s *Server) moveProject(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Project, Workspace string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	respond(w, v.Update(func(d *vault.Data) error { return d.MoveProject(in.Project, in.Workspace) }))
}

// categories lists (GET) or replaces (POST) the password categories.
func (s *Server) categories(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method == "POST" {
		var in struct {
			List    []vault.Category
			Renames map[string]string
		}
		if readJSON(r, &in) != nil {
			jsonErr(w, 400, "requisição inválida")
			return
		}
		if err := v.Update(func(d *vault.Data) error { return d.SetCategories(in.List, in.Renames) }); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
	}
	var list []vault.Category
	_ = v.View(func(d *vault.Data) error { list = append(list, d.Categories...); return nil })
	if list == nil {
		list = []vault.Category{}
	}
	writeJSON(w, map[string]any{"list": list})
}
