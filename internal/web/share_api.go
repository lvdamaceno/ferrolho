package web

import (
	"errors"
	"net/http"
	"strings"

	"github.com/lvdamaceno/ferrolho/internal/share"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// ---- end-to-end encrypted hand-off of single secrets ----

func (s *Server) shareAddress(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var addr string
	if err := v.Update(func(d *vault.Data) (err error) { addr, err = d.ShareAddress(); return }); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	fp, _ := share.Fingerprint(addr)
	writeJSON(w, map[string]string{"address": addr, "fingerprint": fp})
}

// shareSend cifra um segredo para o destinatário. Com "generate", a senha é criada aqui no servidor,
// cifrada e nunca devolvida ao navegador (não passa pela tela nem pela área de transferência). Só com
// "save" explícito uma cópia vai para o cofre; sem ele, cancelar, falhar ou concluir não cria item local.
func (s *Server) shareSend(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		To, Name, Value, Note string
		Generate              *struct {
			Length  int
			Symbols bool
		}
		Save *struct{ Project, Name string }
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	value := in.Value
	if in.Generate != nil {
		if strings.TrimSpace(in.Value) != "" {
			jsonErr(w, 400, "use o segredo digitado ou a senha gerada, não os dois")
			return
		}
		pw, err := vault.GeneratePassword(in.Generate.Length, in.Generate.Symbols)
		if err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		value = pw
	} else if in.Save != nil {
		jsonErr(w, 400, "guardar uma cópia só vale para a senha gerada")
		return
	}
	text, err := share.Seal(in.To, share.Payload{Name: in.Name, Value: value, Note: in.Note})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	fp, _ := share.Fingerprint(in.To)
	saved := ""
	if in.Save != nil {
		name := strings.TrimSpace(in.Save.Name)
		if name == "" {
			name = strings.TrimSpace(in.Name)
		}
		project := strings.TrimSpace(in.Save.Project)
		if project == "" {
			jsonErr(w, 400, "escolha o projeto onde guardar a cópia")
			return
		}
		if err := v.Update(func(d *vault.Data) error { return d.SetSecret(project, name, value) }); err != nil {
			jsonErr(w, 400, err.Error()) // nada é devolvido: o texto cifrado é descartado junto com a senha gerada
			return
		}
		saved = project + " / " + name
	}
	detail := "para " + fp
	if in.Generate != nil {
		detail += ", senha gerada"
		if saved != "" {
			detail += ", cópia guardada"
		}
	}
	_ = v.Update(func(d *vault.Data) error { d.Log("share.send", detail); return nil })
	writeJSON(w, map[string]any{"text": text, "fingerprint": fp, "generated": in.Generate != nil, "saved": saved})
}

// sharePreview abre a mensagem e informa nome e destino, sem gravar nada e sem devolver o valor nem a observação.
func (s *Server) sharePreview(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Text, Project, Env, Name string }
	r.Body = http.MaxBytesReader(w, r.Body, int64(2*share.MaxArmoredSize))
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida ou arquivo cifrado grande demais")
		return
	}
	var pv *vault.ReceivePreview
	err := v.View(func(d *vault.Data) (err error) {
		pv, err = d.PreviewSealed(in.Text, in.Project, in.Env, in.Name)
		return
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, pv)
}

func (s *Server) shareReceive(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	// ReplaceAt: token devolvido pela pré-visualização; só com ele um item existente é substituído (e só se não mudou).
	var in struct{ Text, Project, Env, Name, ReplaceAt string }
	// O JSON escapa aspas e quebras de linha; 2x cobre o texto cifrado com folga.
	r.Body = http.MaxBytesReader(w, r.Body, int64(2*share.MaxArmoredSize))
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida ou arquivo cifrado grande demais")
		return
	}
	var p *share.Payload
	var saved string
	err := v.Update(func(d *vault.Data) (err error) {
		p, saved, err = d.ReceiveSealed(in.Text, in.Project, in.Env, in.Name, vault.ReceiveOpts{ReplaceAt: in.ReplaceAt})
		return
	})
	if errors.Is(err, vault.ErrReceiveCollision) {
		jsonErr(w, 409, err.Error())
		return
	}
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]string{"name": saved, "note": p.Note})
}
