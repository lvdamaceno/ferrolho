package web

import (
	"context"
	"net/http"
	"sort"

	"github.com/lvdamaceno/ferrolho/internal/connector"
	"github.com/lvdamaceno/ferrolho/internal/vault"
)

// Painel «O que pode sair deste computador?».
//
// Toda operação do Ferrolho que contata a internet parte de um clique do usuário e só roda com o
// cofre aberto. Cada uma é registrada no cofre (cifrado, consultável offline) só com campos fixos:
// serviço do catálogo abaixo, ação, horário, quem iniciou e se deu certo. Nunca entram senhas,
// tokens, hashes, valores, URLs nem mensagens de erro.

// O que cada serviço recebe (códigos traduzidos pela interface).
const (
	sendsToken  = "token"  // o token de acesso da conta, como credencial
	sendsVars   = "vars"   // valores de variáveis, só ao enviar (push)
	sendsPrefix = "prefix" // os 5 primeiros caracteres do SHA-1 da senha (k-anonimato)
	sendsNone   = "none"   // nada do cofre
)

// egressService descreve um destino externo possível.
type egressService struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Host  string   `json:"host"`
	Sends []string `json:"sends"`
	// Kind: "connector" (precisa ser ligado e ter conta), "manual" (roda só quando o usuário pede).
	Kind string `json:"kind"`
}

// connectorHosts é o endereço de cada conector. O teste confere que todo conector do registro aparece aqui.
var connectorHosts = map[string]string{
	"vercel": "api.vercel.com", "netlify": "api.netlify.com", "heroku": "api.heroku.com", "railway": "backboard.railway.com",
	"digitalocean": "api.digitalocean.com", "cloudflare": "api.cloudflare.com", "fly": "api.fly.io", "github": "api.github.com",
}

const (
	egHIBP      = "hibp"
	egUpdate    = "github-update"
	egRender    = "render"
	egConnector = "connectors" // operação sobre vários conectores de uma vez
)

func egressCatalog() []egressService {
	out := []egressService{
		{ID: egHIBP, Name: "Have I Been Pwned", Host: "api.pwnedpasswords.com", Sends: []string{sendsPrefix}, Kind: "manual"},
		{ID: egUpdate, Name: "GitHub (atualizações)", Host: "api.github.com, github.com", Sends: []string{sendsNone}, Kind: "manual"},
		{ID: egRender, Name: "Render", Host: "api.render.com", Sends: []string{sendsToken, sendsVars}, Kind: "connector"},
	}
	for _, c := range connector.Registry() {
		i := c.Info()
		out = append(out, egressService{ID: i.ID, Name: i.Name, Host: connectorHosts[i.ID], Sends: []string{sendsToken, sendsVars}, Kind: "connector"})
	}
	return out
}

func egressKnown(id string) bool {
	if id == egConnector {
		return true
	}
	for _, s := range egressCatalog() {
		if s.ID == id {
			return true
		}
	}
	return false
}

// ---------- registro ----------

type egressCtxKey struct{}
type egressNote struct {
	service string
	sent    bool // a operação vai de fato contatar o serviço
}

// markEgress avisa o registro que a operação vai contatar o serviço id. Os handlers chamam logo antes
// da chamada de rede, depois de validar o pedido: o que é recusado antes de sair não é registrado.
func markEgress(r *http.Request, id string) {
	if n, _ := r.Context().Value(egressCtxKey{}).(*egressNote); n != nil {
		n.sent = true
		if egressKnown(id) {
			n.service = id
		}
	}
}

// connectorReady diz se o conector id está ligado e tem conta (ou, no Render, chave): só então algo sai.
func connectorReady(v *vault.Vault, id string) bool {
	ok := false
	_ = v.View(func(d *vault.Data) error {
		if id == egRender {
			ok = len(d.Settings.RenderKeys) > 0
		} else if c := d.Settings.Connectors[id]; c != nil {
			ok = c.Enabled && len(c.Accounts) > 0
		}
		return nil
	})
	return ok
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

// egress envolve um handler que contata a internet e registra a operação, mas só se o handler chamou
// markEgress (ou seja, se algo realmente ia sair). Depois disso, status abaixo de 400 = deu certo e
// qualquer outro = falhou (ok=false).
func (s *Server) egress(service, action string, h func(http.ResponseWriter, *http.Request, *vault.Vault)) func(http.ResponseWriter, *http.Request, *vault.Vault) {
	return func(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
		note := &egressNote{service: service}
		r = r.WithContext(context.WithValue(r.Context(), egressCtxKey{}, note))
		sw := &statusWriter{ResponseWriter: w, code: http.StatusOK}
		h(sw, r, v)
		if note.sent {
			ok := sw.code < 400
			_ = v.Update(func(d *vault.Data) error { d.LogEgress(note.service, action, "user", ok); return nil })
		}
	}
}

// ---------- painel ----------

type egressSvcView struct {
	egressService
	Enabled  bool     `json:"enabled"`
	Accounts []string `json:"accounts"`
}

func (s *Server) egressAPI(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	cat := egressCatalog()
	view := make([]egressSvcView, 0, len(cat))
	var exts []map[string]any
	var log []vault.EgressEntry
	_ = v.View(func(d *vault.Data) error {
		for _, c := range cat {
			sv := egressSvcView{egressService: c, Accounts: []string{}}
			switch {
			case c.Kind == "manual":
				sv.Enabled = true
			case c.ID == egRender:
				for _, k := range d.Settings.RenderKeys {
					sv.Accounts = append(sv.Accounts, k.Label)
				}
				sv.Enabled = d.ConnectorEnabled(egRender) && len(sv.Accounts) > 0
			default:
				if cfg := d.Settings.Connectors[c.ID]; cfg != nil {
					for _, a := range cfg.Accounts {
						sv.Accounts = append(sv.Accounts, a.Label)
					}
				}
				sv.Enabled = d.ConnectorEnabled(c.ID) && len(sv.Accounts) > 0
			}
			view = append(view, sv)
		}
		for _, e := range d.Settings.Extensions {
			exts = append(exts, map[string]any{"name": e.Name, "created_at": e.CreatedAt})
		}
		log = append(log, d.Egress...)
		return nil
	})
	if exts == nil {
		exts = []map[string]any{}
	}
	sort.SliceStable(view, func(i, j int) bool { return view[i].Enabled && !view[j].Enabled })
	for i, j := 0, len(log)-1; i < j; i, j = i+1, j-1 {
		log[i], log[j] = log[j], log[i]
	}
	total := len(log)
	if len(log) > 100 {
		log = log[:100]
	}
	if log == nil {
		log = []vault.EgressEntry{}
	}
	lan := s.lanViewNow()
	devs := make([]map[string]any, 0, len(lan.Devices))
	for _, d := range lan.Devices {
		devs = append(devs, map[string]any{"name": d.Name, "created": d.Created, "last_seen": d.LastSeen, "expired": d.Expired})
	}
	writeJSON(w, map[string]any{
		"services":   view,
		"extensions": exts,
		"lan":        map[string]any{"enabled": lan.Enabled, "devices": devs},
		"remote":     s.RemoteHost != "",
		"log":        log,
		"log_total":  total,
	})
}
