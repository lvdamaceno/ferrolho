package vault

import (
	"encoding/json"
	"errors"
	"os"
)

// HandoverOptions chooses what a handover copy leaves out. Two things are always
// left out: the key used to receive sealed secrets (it belongs to the person
// handing over) and the backup settings.
type HandoverOptions struct {
	DropHistory    bool     // previous values of every secret
	DropAudit      bool     // the action log
	DropTrash      bool     // deleted items still kept for 30 days
	DropConnectors bool     // hosting API tokens (Render keys and connector accounts)
	Projects       []string // if set, only these projects are copied (nothing else leaves)
	Category       string   // if set, from the "Senhas" project only the logins of this category are copied
}

// WriteHandoverCopy writes a new, separate vault file at dst holding a copy of
// this vault's data, protected by newPassword only (no key file, no recovery
// key). The original vault is not modified. dst must not exist.
func (v *Vault) WriteHandoverCopy(dst, newPassword string, opt HandoverOptions, params KDFParams) error {
	if err := CheckPassword(newPassword); err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return errors.New("o arquivo de destino já existe")
	}
	var cp Data
	err := v.View(func(d *Data) error {
		raw, err := json.Marshal(d)
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, &cp)
	})
	if err != nil {
		return err
	}
	cp.Settings.ShareKey = nil
	cp.Settings.Extensions = nil // pairings belong to this computer, not to the recipient
	cp.Settings.Backup = BackupSettings{}
	if len(opt.Projects) > 0 || opt.Category != "" {
		keep := map[string]bool{}
		for _, n := range opt.Projects {
			keep[n] = true
		}
		if opt.Category != "" {
			keep["Senhas"] = true
		}
		for n := range cp.Projects {
			if !keep[n] {
				delete(cp.Projects, n)
			}
		}
		if len(cp.Projects) == 0 {
			return errors.New("nada para entregar com essa seleção")
		}
		if opt.Category != "" {
			if p := cp.Projects["Senhas"]; p != nil {
				for k, sec := range p.Secrets {
					if sec.Category != opt.Category || sec.Kind == "wifi" {
						delete(p.Secrets, k)
					}
				}
				if len(p.Secrets) == 0 {
					return errors.New("nenhuma senha nessa categoria")
				}
			}
		}
		// a partial copy never carries the rest of the vault along
		if opt.Category == "" {
			cp.Categories = nil
		}
		cp.Audit, cp.Trash = nil, nil
		cp.Settings.RenderAPIKey, cp.Settings.RenderKeys, cp.Settings.Connectors = "", nil, nil
	}
	if opt.DropConnectors {
		cp.Settings.RenderAPIKey = ""
		cp.Settings.RenderKeys = nil
		cp.Settings.Connectors = nil
	}
	cp.Egress = nil // descreve a atividade deste computador: nunca vai na cópia
	if opt.DropAudit {
		cp.Audit = nil
	}
	if opt.DropTrash {
		cp.Trash = nil
	}
	if opt.DropHistory {
		for _, p := range cp.Projects {
			for _, e := range p.Envs {
				for _, s := range e.Vars {
					s.History = nil
				}
			}
			for _, s := range p.Secrets {
				s.History = nil
			}
		}
	}
	nv, err := Create(dst, newPassword, params)
	if err != nil {
		return err
	}
	defer nv.Lock()
	if err := nv.Update(func(d *Data) error {
		*d = cp
		d.addAudit("handover", "cópia de entrega criada")
		return nil
	}); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return nil
}
