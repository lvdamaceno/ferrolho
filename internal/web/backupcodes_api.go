package web

import (
	"net/http"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// Códigos de recuperação de 2FA de um item (ver vault/backupcodes.go).
//
//	GET  /api/codes?project=&name=   contagens e a lista de usados (sem valores)
//	POST /api/codes {action: import|next|use|undo|clear, project, name, ...}
//
// Os valores só saem em «next», um por vez, e exigem reautenticação como a revelação de itens. Revelar
// não consome o código: «use» é uma ação à parte, depois de o site aceitá-lo.
func (s *Server) backupCodesAPI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method == http.MethodGet {
		q := r.URL.Query()
		type usedRow struct {
			ID     string    `json:"id"`
			UsedAt time.Time `json:"used_at"`
		}
		used := []usedRow{}
		left, total := 0, 0
		err := v.View(func(d *vault.Data) error {
			it, err := d.GetSecret(q.Get("project"), q.Get("name"))
			if err != nil {
				return err
			}
			var u int
			left, u = vault.BackupCodeCounts(it)
			total = left + u
			for _, c := range it.BackupCodes {
				if c.UsedAt != nil {
					used = append(used, usedRow{c.ID, *c.UsedAt})
				}
			}
			return nil
		})
		if err != nil {
			jsonErr(w, 404, err.Error())
			return
		}
		writeJSON(w, map[string]any{"left": left, "total": total, "used": used})
		return
	}
	var in struct {
		Action, Project, Name, ID, Text string
		Replace                         bool
	}
	if r.Method != http.MethodPost || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	switch in.Action {
	case "import":
		codes, err := vault.ParseBackupCodes(in.Text)
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		var added int
		if err := v.Update(func(d *vault.Data) (err error) {
			added, err = d.ImportBackupCodes(in.Project, in.Name, codes, in.Replace)
			return
		}); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]int{"added": added})
	case "next":
		if s.needReauth(w) {
			return
		}
		var id, code string
		var left int
		if err := v.Update(func(d *vault.Data) (err error) { id, code, left, err = d.NextBackupCode(in.Project, in.Name); return }); err != nil {
			jsonErr(w, 404, err.Error())
			return
		}
		writeJSON(w, map[string]any{"id": id, "code": code, "left": left})
	case "use":
		respond(w, v.Update(func(d *vault.Data) error { return d.MarkBackupCodeUsed(in.Project, in.Name, in.ID) }))
	case "undo":
		respond(w, v.Update(func(d *vault.Data) error { return d.UndoBackupCodeUsed(in.Project, in.Name, in.ID) }))
	case "clear":
		if s.needReauth(w) {
			return
		}
		respond(w, v.Update(func(d *vault.Data) error { return d.ClearBackupCodes(in.Project, in.Name) }))
	default:
		jsonErr(w, 400, "ação desconhecida")
	}
}
