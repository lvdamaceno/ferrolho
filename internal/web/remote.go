package web

import (
	"net/http"
	"regexp"
	"strings"
)

// Acesso remoto opcional (Tailscale).
//
// O servidor continua escutando só em 127.0.0.1. Com `tailscale serve`, o Tailscale
// termina o HTTPS e repassa as requisições para cá, com o nome da máquina no cabeçalho
// Host. Quando RemoteHost está definido, esse nome (e só ele) é aceito além do
// endereço local, com um perfil restrito: só as rotas de uso diário no celular
// (ver remoteAllowed), nada de exportar, backup, entrega do cofre, extensão,
// biometria, conectores ou configurações de segurança.

var remoteHostRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*\.ts\.net$`)

// ValidRemoteHost diz se name é um nome de máquina do Tailscale (xxx.tailnet.ts.net).
func ValidRemoteHost(name string) bool { return len(name) <= 253 && remoteHostRe.MatchString(name) }

// remoteStatic são os arquivos da interface (somente leitura, sem dados).
var remoteStatic = map[string]bool{
	"/": true, "/index.html": true, "/app.js": true, "/style.css": true, "/brands.js": true, "/qr.js": true,
	"/favicon.svg": true, "/favicon.ico": true, "/apple-touch-icon.png": true, "/icon.png": true,
	"/icon-512.png": true, "/icon-maskable.png": true, "/manifest.webmanifest": true,
}

// remoteAPI são as rotas liberadas para quem chega pelo acesso remoto.
var remoteAPI = map[string]bool{
	"/api/state": true, "/api/unlock": true, "/api/lock": true, "/api/reauth": true,
	"/api/tree": true, "/api/reveal": true, "/api/secret": true, "/api/var": true, "/api/env": true,
	"/api/meta": true, "/api/totp": true, "/api/codes": true, "/api/generate": true, "/api/categories": true,
	"/api/trash": true, "/api/health": true, "/api/audit": true, "/api/releases": true, "/api/releases/seen": true,
	// troca segura: só cifra o que o celular manda ou grava um segredo recebido; não lê nada do cofre
	"/api/share/address": true, "/api/share/send": true, "/api/share/preview": true, "/api/share/receive": true,
}

func remoteAllowed(r *http.Request) bool {
	p := r.URL.Path
	if remoteAPI[p] {
		return true
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	return remoteStatic[p] || strings.HasPrefix(p, "/guide/")
}

// isRemote diz se a requisição chegou pelo nome do acesso remoto.
func (s *Server) isRemote(r *http.Request) bool { return s.RemoteHost != "" && r.Host == s.RemoteHost }

// remoteGuard aplica as checagens extras do acesso remoto; responde e devolve false se recusar.
func (s *Server) remoteGuard(w http.ResponseWriter, r *http.Request) bool {
	// Funnel publicaria o serviço na internet aberta: nunca aceitar.
	if r.Header.Get("Tailscale-Funnel-Request") != "" {
		http.Error(w, "acesso público recusado", http.StatusForbidden)
		return false
	}
	// Opcional: só a conta informada (o Tailscale preenche este cabeçalho).
	if s.RemoteLogin != "" && !strings.EqualFold(r.Header.Get("Tailscale-User-Login"), s.RemoteLogin) {
		http.Error(w, "conta não autorizada", http.StatusForbidden)
		return false
	}
	if !remoteAllowed(r) {
		jsonErr(w, http.StatusForbidden, "indisponível pelo acesso remoto; use o Ferrolho no computador")
		return false
	}
	return true
}

// secureCookieWriter marca os cookies como Secure nas respostas remotas (HTTPS).
type secureCookieWriter struct {
	http.ResponseWriter
	patched bool
}

func (w *secureCookieWriter) patch() {
	if w.patched {
		return
	}
	w.patched = true
	vals := w.Header().Values("Set-Cookie")
	for i, v := range vals {
		if !strings.Contains(strings.ToLower(v), "; secure") {
			vals[i] = v + "; Secure"
		}
	}
	if len(vals) > 0 {
		w.Header()["Set-Cookie"] = vals
	}
}

func (w *secureCookieWriter) WriteHeader(code int) { w.patch(); w.ResponseWriter.WriteHeader(code) }
func (w *secureCookieWriter) Write(b []byte) (int, error) {
	w.patch()
	return w.ResponseWriter.Write(b)
}
