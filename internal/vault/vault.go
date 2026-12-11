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
	"crypto/sha256"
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
	ErrKeyFile       = errors.New("este cofre exige o arquivo-chave além da senha")
	ErrNoRecovery    = errors.New("este cofre não tem chave de recuperação")
)

// KDFParams are the Argon2id cost parameters stored in the vault header.
type KDFParams struct {
	Time      uint32 `json:"time"`
	MemoryKiB uint32 `json:"memory_kib"`
	Threads   uint8  `json:"threads"`
}

// Limites aceitos para os parâmetros do Argon2id lidos de um arquivo, para que
// um cabeçalho malicioso não force trabalho ou memória excessivos.
const (
	MaxKDFTime      = 16
	MaxKDFMemoryKiB = 1024 * 1024 // 1 GiB
	MaxKDFThreads   = 16
)

// ValidateKDF rejeita parâmetros fora dos limites antes de iniciar a derivação.
func ValidateKDF(p KDFParams) error {
	if p.Time < 1 || p.MemoryKiB < 8 || p.Threads < 1 {
		return errors.New("parâmetros de KDF inválidos")
	}
	if p.Time > MaxKDFTime || p.MemoryKiB > MaxKDFMemoryKiB || p.Threads > MaxKDFThreads {
		return errors.New("parâmetros de KDF acima do limite aceito (cofre ou backup possivelmente malicioso)")
	}
	return nil
}

// DefaultKDF is deliberately expensive (~1s, 256 MiB) to slow down brute force.
var DefaultKDF = KDFParams{Time: 3, MemoryKiB: 256 * 1024, Threads: 4}

type fileFormat struct {
	Version    int       `json:"version"`
	KDF        string    `json:"kdf"`
	Params     KDFParams `json:"params"`
	Salt       []byte    `json:"salt"`
	WrappedKey []byte    `json:"wrapped_key"`        // nonce || ciphertext of the DEK
	Data       []byte    `json:"data"`               // nonce || ciphertext of Data JSON
	KeyFile    bool      `json:"keyfile,omitempty"`  // the KEK also depends on a key file
	Recovery   []byte    `json:"recovery,omitempty"` // DEK wrapped by the recovery key
}

// Vault is an open (unlocked) vault. All exported methods are goroutine-safe.
type Vault struct {
	mu   sync.Mutex
	path string
	hdr  fileFormat
	dek  []byte
	kf   []byte // sha256 of the key file this vault was opened with (nil if none)
	data Data
}

// Exists reports whether a vault file exists at path.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func deriveKEK(password string, kf []byte, salt []byte, p KDFParams) []byte {
	in := []byte(password)
	if len(kf) > 0 {
		in = append(append(in, 0), kf...)
	}
	defer wipe(in)
	return argon2.IDKey(in, salt, p.Time, p.MemoryKiB, p.Threads, chacha20poly1305.KeySize)
}

// KeyFileHash condenses key file contents into the value mixed into the KEK.
func KeyFileHash(content []byte) []byte {
	if len(content) == 0 {
		return nil
	}
	h := sha256.Sum256(content)
	return h[:]
}

// NewKeyFile returns 64 random bytes suitable as a key file.
func NewKeyFile() ([]byte, error) {
	b := make([]byte, 64)
	_, err := rand.Read(b)
	return b, err
}

// NeedsKeyFile reports whether the vault at path requires a key file (no password needed).
func NeedsKeyFile(path string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var h fileFormat
	if err := json.Unmarshal(raw, &h); err != nil {
		return false, err
	}
	return h.KeyFile, nil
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
	suffix := ""
	if h.KeyFile && purpose == "dek" { // only the password-wrapped copy depends on the key file
		suffix = "/kf"
	}
	return []byte(fmt.Sprintf("ferrolho/v%d/%s/%s/%d/%d/%d%s", h.Version, purpose, h.KDF, h.Params.Time, h.Params.MemoryKiB, h.Params.Threads, suffix))
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// Create makes a new vault protected by password. It fails if the file exists.
func Create(path, password string, params KDFParams) (*Vault, error) {
	return CreateWithKeyFile(path, password, nil, params)
}

// CreateWithKeyFile is Create with an optional key file (its contents) required to open the vault.
func CreateWithKeyFile(path, password string, keyFile []byte, params KDFParams) (*Vault, error) {
	if err := CheckPassword(password); err != nil {
		return nil, err
	}
	if Exists(path) {
		return nil, ErrExists
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	v := &Vault{path: path, data: newData(), kf: KeyFileHash(keyFile)}
	v.hdr = fileFormat{Version: formatVersion, KDF: "argon2id", Params: params, Salt: make([]byte, 32), KeyFile: v.kf != nil}
	v.dek = make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(v.hdr.Salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(v.dek); err != nil {
		return nil, err
	}
	kek := deriveKEK(password, v.kf, v.hdr.Salt, params)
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
func Open(path, password string) (*Vault, error) { return OpenWithKeyFile(path, password, nil) }

// OpenWithKeyFile unlocks a vault that may require a key file (its contents).
func OpenWithKeyFile(path, password string, keyFile []byte) (*Vault, error) {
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
	if err := ValidateKDF(p); err != nil {
		return nil, err
	}
	if v.hdr.KeyFile {
		if len(keyFile) == 0 {
			return nil, ErrKeyFile
		}
		v.kf = KeyFileHash(keyFile)
	}
	kek := deriveKEK(password, v.kf, v.hdr.Salt, p)
	defer wipe(kek)
	dek, err := open(kek, v.hdr.WrappedKey, v.hdr.aad("dek"))
	if err != nil {
		return nil, ErrWrongPassword
	}
	return v.finishOpen(dek)
}

func (v *Vault) finishOpen(dek []byte) (*Vault, error) {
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
	if err := CheckPassword(newPassword); err != nil {
		return err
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
	kek := deriveKEK(newPassword, v.kf, v.hdr.Salt, params)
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

// SetKeyFile requires (keyFile != nil) or stops requiring (nil) a key file to
// open the vault. The master password is needed to derive the new key.
func (v *Vault) SetKeyFile(password string, keyFile []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	old, oldKF := v.hdr, v.kf
	restore := func() { v.hdr, v.kf = old, oldKF }
	v.kf = KeyFileHash(keyFile)
	v.hdr.KeyFile = v.kf != nil
	v.hdr.Salt = make([]byte, 32)
	if _, err := rand.Read(v.hdr.Salt); err != nil {
		restore()
		return err
	}
	kek := deriveKEK(password, v.kf, v.hdr.Salt, v.hdr.Params)
	defer wipe(kek)
	wrapped, err := seal(kek, v.dek, v.hdr.aad("dek"))
	if err != nil {
		restore()
		return err
	}
	v.hdr.WrappedKey = wrapped
	if v.kf != nil {
		v.data.addAudit("keyfile", "arquivo-chave ativado")
	} else {
		v.data.addAudit("keyfile", "arquivo-chave desativado")
	}
	if err := v.saveLocked(); err != nil {
		restore()
		return err
	}
	return nil
}

// HasKeyFile reports whether a key file is required.
func (v *Vault) HasKeyFile() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.hdr.KeyFile
}
