package web

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/lvdamaceno/ferrolho/internal/vault"
	"github.com/lvdamaceno/ferrolho/internal/winhello"
)

// Quick unlock with a security key / passkey (WebAuthn + the PRF extension).
//
// The browser creates a credential and asks the authenticator for a secret (PRF)
// that never leaves the browser; with it, the browser encrypts the master password
// (AES-GCM) and the encrypted blob is kept next to the vault. To unlock, the
// browser asks the authenticator again (touch / PIN / biometrics), decrypts the
// blob and signs in with the normal password route. The server never sees the PRF
// secret, and the blob alone is useless. WebAuthn needs the host name "localhost"
// (browsers refuse an IP address), so the page is opened on localhost for this.

type fidoBlob struct {
	CredID string `json:"cred_id"` // base64 credential id
	Salt   string `json:"salt"`    // base64 PRF salt
	Blob   string `json:"blob"`    // base64 nonce+ciphertext of the master password
}

func fidoPath(vaultPath string) string { return vaultPath + ".fido" }

func fidoEnabled(vaultPath string) bool {
	_, err := os.Stat(fidoPath(vaultPath))
	return err == nil
}

func validB64(s string, max int) bool {
	if s == "" || len(s) > max {
		return false
	}
	_, err := base64.StdEncoding.DecodeString(s)
	return err == nil
}

// fidoInfo hands the (public) credential data to the unlock screen.
func (s *Server) fidoInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonErr(w, 405, "método não permitido")
		return
	}
	raw, err := os.ReadFile(fidoPath(s.Path))
	if err != nil {
		jsonErr(w, 404, "chave de segurança não configurada")
		return
	}
	var b fidoBlob
	if json.Unmarshal(raw, &b) != nil {
		jsonErr(w, 500, "dado da chave de segurança inválido")
		return
	}
	writeJSON(w, b)
}

func (s *Server) fidoEnable(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var b fidoBlob
	if r.Method != "POST" || readJSON(r, &b) != nil || !validB64(b.CredID, 2048) || !validB64(b.Salt, 128) || !validB64(b.Blob, 4096) {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	if s.needReauth(w) {
		return
	}
	raw, _ := json.Marshal(b)
	if err := os.WriteFile(fidoPath(s.Path), raw, 0o600); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	_ = v.Update(func(d *vault.Data) error { d.Log("fido.enable", ""); return nil })
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) fidoDisable(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	if r.Method != "POST" || s.needReauth(w) {
		return
	}
	_ = os.Remove(fidoPath(s.Path))
	_ = v.Update(func(d *vault.Data) error { d.Log("fido.disable", ""); return nil })
	writeJSON(w, map[string]bool{"ok": true})
}

// helloSet turns Windows Hello on (it needs the master password once, to store it
// protected by Hello) or off.
func (s *Server) helloSet(w http.ResponseWriter, r *http.Request, v *vault.Vault) {
	var in struct {
		Action, Password string
		Keyfile          []byte
	}
	if r.Method != "POST" || readJSON(r, &in) != nil {
		jsonErr(w, 400, "requisição inválida")
		return
	}
	if in.Action == "disable" {
		winhello.Disable(s.Path)
		_ = v.Update(func(d *vault.Data) error { d.Log("hello.disable", ""); return nil })
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	if in.Action != "enable" || !winhello.Supported() {
		jsonErr(w, 400, winhello.ErrUnsupported.Error())
		return
	}
	s.mu.Lock()
	if wait := time.Until(s.nextTry); wait > 0 {
		s.mu.Unlock()
		jsonErr(w, 429, fmt.Sprintf("muitas tentativas; aguarde %ds", int(wait.Seconds())+1))
		return
	}
	s.mu.Unlock()
	chk, err := vault.OpenWithKeyFile(s.Path, in.Password, in.Keyfile)
	s.mu.Lock()
	if err != nil {
		s.fails++
		s.nextTry = time.Now().Add(time.Duration(1<<min(s.fails, 6)) * time.Second)
		s.mu.Unlock()
		jsonErr(w, 401, err.Error())
		return
	}
	s.fails = 0
	s.mu.Unlock()
	chk.Lock()
	if err := winhello.Enable(s.Path, in.Password); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	_ = v.Update(func(d *vault.Data) error { d.Log("hello.enable", ""); return nil })
	writeJSON(w, map[string]bool{"ok": true})
}

// forgetQuickUnlock drops stored passwords of Hello and security keys; used when the
// master password changes (they would no longer match).
func (s *Server) forgetQuickUnlock() {
	winhello.Disable(s.Path)
	_ = os.Remove(fidoPath(s.Path))
}
