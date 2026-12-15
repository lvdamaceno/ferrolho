package web

import (
	"net/http"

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

func (s *Server) shareSend(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ To, Name, Value, Note string }
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	text, err := share.Seal(in.To, share.Payload{Name: in.Name, Value: in.Value, Note: in.Note})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	fp, _ := share.Fingerprint(in.To)
	_ = v.Update(func(d *vault.Data) error { d.Log("share.send", "para "+fp); return nil })
	writeJSON(w, map[string]string{"text": text, "fingerprint": fp})
}

func (s *Server) shareReceive(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct{ Text, Project, Env, Name string }
	// O JSON escapa aspas e quebras de linha; 2x cobre o texto cifrado com folga.
	r.Body = http.MaxBytesReader(w, r.Body, int64(2*share.MaxArmoredSize))
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida ou arquivo cifrado grande demais")
		return
	}
	var p *share.Payload
	var saved string
	err := v.Update(func(d *vault.Data) (err error) {
		p, saved, err = d.ReceiveSealed(in.Text, in.Project, in.Env, in.Name)
		return
	})
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]string{"name": saved, "note": p.Note})
}
