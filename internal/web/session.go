package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/touchid"
	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/winhello"
)

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kf := false
	if vault.Exists(s.Path) {
		kf, _ = vault.NeedsKeyFile(s.Path)
	}
	// Pelo celular (acesso restrito) não há Touch ID, Windows Hello nem chave de segurança: são do computador.
	restricted := s.restricted(r)
	writeJSON(w, map[string]any{"exists": vault.Exists(s.Path), "unlocked": s.v != nil, "touchid": touchid.Enabled(s.Path) && !restricted, "hello": winhello.Enabled(s.Path) && !restricted, "hello_ok": winhello.Supported() && !restricted, "fido": fidoEnabled(s.Path) && !restricted, "keyfile": kf,
		"restricted": restricted, "app": s.AppMode, "quit": s.Quit != nil && !restricted, "stale": s.binaryReplaced(), "version": s.Version, "vault": strings.TrimSuffix(filepath.Base(s.Path), ".db"), "vaults": s.vaultNames()})
}

func (s *Server) startSession(w http.ResponseWriter, v *vault.Vault) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	s.session = hex.EncodeToString(b)
	s.v = v
	s.lastSeen = time.Now()
	s.reauthUntil = time.Now().Add(s.Reauth) // just authenticated
	s.fails = 0
	http.SetCookie(w, &http.Cookie{Name: "ferrolho_session", Value: s.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string
		Keyfile  []byte
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := vault.CreateWithKeyFile(s.Path, in.Password, in.Keyfile, s.KDF)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	s.startSession(w, v)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) unlock(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string
		Keyfile  []byte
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
	// A senha é conferida antes de travar o cofre aberto: uma tentativa errada (por exemplo, no celular)
	// não derruba a sessão de quem está usando o computador.
	v, err := vault.OpenWithKeyFile(s.Path, in.Password, in.Keyfile)
	if errors.Is(err, vault.ErrKeyFile) { // not a guess: don't penalize
		jsonErr(w, 401, err.Error())
		return
	}
	if err != nil {
		s.fails++
		backoff := time.Duration(1<<min(s.fails, 6)) * time.Second // 2s .. 64s
		s.nextTry = time.Now().Add(backoff)
		jsonErr(w, 401, err.Error())
		return
	}
	s.replaceOpen()
	s.startSession(w, v)
	writeJSON(w, map[string]bool{"ok": true})
}

// replaceOpen trava o cofre aberto (se houver) logo antes de uma nova sessão ocupar o lugar.
// Chamar com s.mu preso.
func (s *Server) replaceOpen() {
	if s.v != nil {
		s.v.Lock()
		s.v = nil
	}
}

// restricted diz se a requisição chegou pelo celular (rede local) ou pelo acesso remoto.
func (s *Server) restricted(r *http.Request) bool { return isLANReq(r) || s.isRemote(r) }

// quickUnlock builds the handler of a biometric unlock (Touch ID, Windows Hello): the
// system shows its own prompt, hands back the stored master password, and the
// vault opens with the usual rate limit.
func (s *Server) quickUnlock(name string, enabled func(string) bool, get func(string) (string, error), redo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			jsonErr(w, 405, "método não permitido")
			return
		}
		var tin struct{ Keyfile []byte }
		_ = readJSON(r, &tin)
		s.mu.Lock()
		defer s.mu.Unlock()
		if !enabled(s.Path) {
			jsonErr(w, 400, name+" não está ativado")
			return
		}
		if wait := time.Until(s.nextTry); wait > 0 {
			jsonErr(w, 429, fmt.Sprintf("aguarde %ds", int(wait.Seconds())+1))
			return
		}
		pw, err := get(s.Path)
		if err != nil {
			jsonErr(w, 401, name+" não concluído: "+err.Error())
			return
		}
		v, err := vault.OpenWithKeyFile(s.Path, pw, tin.Keyfile)
		if err != nil {
			jsonErr(w, 401, err.Error()+" — "+redo)
			return
		}
		s.replaceOpen()
		s.startSession(w, v)
		writeJSON(w, map[string]bool{"ok": true})
	}
}

// reveal returns one value (and its history) on demand, logging the access.
// needReauth answers 403 {code:"reauth"} unless the user confirmed recently.
func (s *Server) needReauth(w http.ResponseWriter) bool {
	s.mu.Lock()
	ok := s.Reauth <= 0 || time.Now().Before(s.reauthUntil)
	s.mu.Unlock()
	if ok {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "confirme sua identidade para ver valores", "code": "reauth"})
	return true
}

// reauth confirms the user again (master password or Touch ID) without
// replacing the open vault.
func (s *Server) reauth(w http.ResponseWriter, r *http.Request, _ *vault.Vault) {
	var in struct {
		Password string
		Touchid  bool
		Keyfile  []byte
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	// Touch ID é do computador: um celular não pode fazer o prompt aparecer aqui para ganhar a reautenticação.
	if in.Touchid && s.restricted(r) {
		jsonErr(w, http.StatusForbidden, "Touch ID só está disponível no computador")
		return
	}
	s.mu.Lock()
	if wait := time.Until(s.nextTry); wait > 0 {
		s.mu.Unlock()
		jsonErr(w, 429, fmt.Sprintf("muitas tentativas; aguarde %ds", int(wait.Seconds())+1))
		return
	}
	s.mu.Unlock()
	pw := in.Password
	if in.Touchid {
		if !touchid.Enabled(s.Path) {
			jsonErr(w, 400, "Touch ID não está ativado")
			return
		}
		var err error
		if pw, err = touchid.Get(s.Path); err != nil {
			jsonErr(w, 401, "Touch ID não concluído: "+err.Error())
			return
		}
	}
	chk, err := vault.OpenWithKeyFile(s.Path, pw, in.Keyfile)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.fails++
		s.nextTry = time.Now().Add(time.Duration(1<<min(s.fails, 6)) * time.Second)
		jsonErr(w, 401, err.Error())
		return
	}
	chk.Lock()
	s.fails = 0
	s.reauthUntil = time.Now().Add(s.Reauth)
	writeJSON(w, map[string]bool{"ok": true})
}
