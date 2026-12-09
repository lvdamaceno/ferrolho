// Package vault implements Ferrolho's encrypted, local-only secret store.
//
// Design:
//   - A random 256-bit data key (DEK) encrypts the whole vault (XChaCha20-Poly1305),
//     so even project and variable names are not visible on disk.
//   - The DEK is wrapped by a key-encryption key (KEK) derived from the master
//     password with Argon2id. Changing the password only re-wraps the DEK.
//   - Every save uses a fresh random nonce and an atomic file replace (0600).
package vault

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

const formatVersion = 1

var (
	ErrWrongPassword = errors.New("senha mestra incorreta (ou cofre corrompido)")
	ErrLocked        = errors.New("cofre travado")
	ErrExists        = errors.New("já existe um cofre neste caminho")
)

// KDFParams are the Argon2id cost parameters stored in the vault header.
type KDFParams struct {
	Time      uint32 `json:"time"`
	MemoryKiB uint32 `json:"memory_kib"`
	Threads   uint8  `json:"threads"`
}

// DefaultKDF is deliberately expensive (~1s, 256 MiB) to slow down brute force.
var DefaultKDF = KDFParams{Time: 3, MemoryKiB: 256 * 1024, Threads: 4}

type fileFormat struct {
	Version    int       `json:"version"`
	KDF        string    `json:"kdf"`
	Params     KDFParams `json:"params"`
	Salt       []byte    `json:"salt"`
	WrappedKey []byte    `json:"wrapped_key"` // nonce || ciphertext of the DEK
	Data       []byte    `json:"data"`        // nonce || ciphertext of Data JSON
}

// Vault is an open (unlocked) vault. All exported methods are goroutine-safe.
type Vault struct {
	mu   sync.Mutex
	path string
	hdr  fileFormat
	dek  []byte
	data Data
}

// Exists reports whether a vault file exists at path.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func deriveKEK(password string, salt []byte, p KDFParams) []byte {
	return argon2.IDKey([]byte(password), salt, p.Time, p.MemoryKiB, p.Threads, chacha20poly1305.KeySize)
}

func seal(key, plaintext, aad []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize(), aead.NonceSize()+len(plaintext)+aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, aad), nil
}

func open(key, blob, aad []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	if len(blob) < aead.NonceSize()+aead.Overhead() {
		return nil, errors.New("dados truncados")
	}
	return aead.Open(nil, blob[:aead.NonceSize()], blob[aead.NonceSize():], aad)
}

// aad binds ciphertexts to the header parameters and their purpose.
func (h *fileFormat) aad(purpose string) []byte {
	return []byte(fmt.Sprintf("ferrolho/v%d/%s/%s/%d/%d/%d", h.Version, purpose, h.KDF, h.Params.Time, h.Params.MemoryKiB, h.Params.Threads))
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// Create makes a new vault protected by password. It fails if the file exists.
func Create(path, password string, params KDFParams) (*Vault, error) {
	if len(password) < 8 {
		return nil, errors.New("a senha mestra precisa ter pelo menos 8 caracteres")
	}
	if Exists(path) {
		return nil, ErrExists
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	v := &Vault{path: path, data: newData()}
	v.hdr = fileFormat{Version: formatVersion, KDF: "argon2id", Params: params, Salt: make([]byte, 32)}
	v.dek = make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(v.hdr.Salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(v.dek); err != nil {
		return nil, err
	}
	kek := deriveKEK(password, v.hdr.Salt, params)
	defer wipe(kek)
	wrapped, err := seal(kek, v.dek, v.hdr.aad("dek"))
	if err != nil {
		return nil, err
	}
	v.hdr.WrappedKey = wrapped
	v.data.addAudit("create", "cofre criado")
	if err := v.saveLocked(); err != nil {
		return nil, err
	}
	return v, nil
}

// Open unlocks an existing vault.
func Open(path, password string) (*Vault, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	v := &Vault{path: path}
	if err := json.Unmarshal(raw, &v.hdr); err != nil {
		return nil, fmt.Errorf("arquivo de cofre inválido: %w", err)
	}
	if v.hdr.Version != formatVersion || v.hdr.KDF != "argon2id" {
		return nil, errors.New("versão de cofre não suportada")
	}
	p := v.hdr.Params
	if p.Time < 1 || p.MemoryKiB < 8 || p.Threads < 1 || p.MemoryKiB > 4*1024*1024 {
		return nil, errors.New("parâmetros de KDF inválidos")
	}
	kek := deriveKEK(password, v.hdr.Salt, p)
	defer wipe(kek)
	dek, err := open(kek, v.hdr.WrappedKey, v.hdr.aad("dek"))
	if err != nil {
		return nil, ErrWrongPassword
	}
	v.dek = dek
	plain, err := open(v.dek, v.hdr.Data, v.hdr.aad("data"))
	if err != nil {
		wipe(v.dek)
		return nil, errors.New("cofre corrompido ou adulterado")
	}
	defer wipe(plain)
	if err := json.Unmarshal(plain, &v.data); err != nil {
		wipe(v.dek)
		return nil, err
	}
	v.data.normalize()
	return v, nil
}

func (v *Vault) saveLocked() error {
	if v.dek == nil {
		return ErrLocked
	}
	plain, err := json.Marshal(&v.data)
	if err != nil {
		return err
	}
	defer wipe(plain)
	blob, err := seal(v.dek, plain, v.hdr.aad("data"))
	if err != nil {
		return err
	}
	v.hdr.Data = blob
	out, err := json.Marshal(&v.hdr)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(v.path), ".ferrolho-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), v.path)
}

// View runs fn with read access to the data. fn must not retain d or modify it.
func (v *Vault) View(fn func(d *Data) error) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	return fn(&v.data)
}

// Update runs fn with write access and saves on success. On error the on-disk
// vault is untouched, and the in-memory copy is reloaded from the last save.
func (v *Vault) Update(fn func(d *Data) error) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	snapshot, err := json.Marshal(&v.data)
	if err != nil {
		return err
	}
	defer wipe(snapshot)
	if err := fn(&v.data); err != nil {
		v.data = Data{}
		_ = json.Unmarshal(snapshot, &v.data)
		return err
	}
	if err := v.saveLocked(); err != nil {
		v.data = Data{}
		_ = json.Unmarshal(snapshot, &v.data)
		return err
	}
	return nil
}

// ChangePassword re-wraps the data key under a new password.
func (v *Vault) ChangePassword(newPassword string, params KDFParams) error {
	if len(newPassword) < 8 {
		return errors.New("a senha mestra precisa ter pelo menos 8 caracteres")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	old := v.hdr
	v.hdr.Params = params
	v.hdr.Salt = make([]byte, 32)
	if _, err := rand.Read(v.hdr.Salt); err != nil {
		v.hdr = old
		return err
	}
	kek := deriveKEK(newPassword, v.hdr.Salt, params)
	defer wipe(kek)
	wrapped, err := seal(kek, v.dek, v.hdr.aad("dek"))
	if err != nil {
		v.hdr = old
		return err
	}
	v.hdr.WrappedKey = wrapped
	v.data.addAudit("passwd", "senha mestra alterada")
	if err := v.saveLocked(); err != nil {
		v.hdr = old
		return err
	}
	return nil
}

// Lock wipes the key from memory. The Vault cannot be used afterwards.
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()
	wipe(v.dek)
	v.dek = nil
	v.data = Data{}
}

// Path returns the vault file path.
func (v *Vault) Path() string { return v.path }
