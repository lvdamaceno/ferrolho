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
	DropHistory    bool // previous values of every secret
	DropAudit      bool // the action log
	DropTrash      bool // deleted items still kept for 30 days
	DropConnectors bool // hosting API tokens (Render keys and connector accounts)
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
	cp.Settings.Backup = BackupSettings{}
	if opt.DropConnectors {
		cp.Settings.RenderAPIKey = ""
		cp.Settings.RenderKeys = nil
		cp.Settings.Connectors = nil
	}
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
