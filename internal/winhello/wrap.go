// Package winhello lets a Windows PC unlock the vault with Windows Hello
// (fingerprint, face or PIN). The master password is stored next to the vault,
// encrypted with a key that only exists after Windows Hello verifies the user:
// the key is the (deterministic) RSA signature of a fixed challenge made by a key
// that lives in the Windows "Passport" key store (TPM backed when available) and
// that Windows only lets the signed-in user use after the Hello prompt.
// On other systems this package does nothing.
package winhello

import (
	"crypto/sha256"
	"errors"
	"io"
	"os"

	"crypto/rand"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

// ErrUnsupported is returned where Windows Hello is not available.
var ErrUnsupported = errors.New("Windows Hello só está disponível no Windows")

const info = "ferrolho windows hello v1"

func blobPath(vaultPath string) string { return vaultPath + ".hello" }

// wrap encrypts the master password with a key derived from the Hello secret.
func wrap(secret []byte, password string) ([]byte, error) {
	aead, err := aeadFor(secret)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, []byte(password), []byte(info)), nil
}

func unwrap(secret, blob []byte) (string, error) {
	aead, err := aeadFor(secret)
	if err != nil {
		return "", err
	}
	if len(blob) < aead.NonceSize()+aead.Overhead() {
		return "", errors.New("dado do Windows Hello corrompido")
	}
	pw, err := aead.Open(nil, blob[:aead.NonceSize()], blob[aead.NonceSize():], []byte(info))
	if err != nil {
		return "", errors.New("o Windows Hello não confere com o cofre; ative de novo")
	}
	return string(pw), nil
}

func aeadFor(secret []byte) (cipherAEAD, error) {
	key := make([]byte, chacha20poly1305.KeySize)
	if _, err := io.ReadFull(hkdf.New(sha256.New, secret, nil, []byte(info)), key); err != nil {
		return nil, err
	}
	return chacha20poly1305.NewX(key)
}

type cipherAEAD interface {
	NonceSize() int
	Overhead() int
	Seal(dst, nonce, plaintext, additionalData []byte) []byte
	Open(dst, nonce, ciphertext, additionalData []byte) ([]byte, error)
}

// Enabled tells whether Windows Hello is set up for this vault.
func Enabled(vaultPath string) bool {
	if !Supported() {
		return false
	}
	_, err := os.Stat(blobPath(vaultPath))
	return err == nil
}

// Enable stores the (already verified) master password protected by Windows Hello.
// It signs twice and compares, so a store whose signatures are not deterministic
// is never enabled (the password would be lost).
func Enable(vaultPath, password string) error {
	if !Supported() {
		return ErrUnsupported
	}
	s1, err := deriveSecret(vaultPath, true)
	if err != nil {
		return err
	}
	s2, err := deriveSecret(vaultPath, false)
	if err != nil {
		return err
	}
	if string(s1) != string(s2) {
		return errors.New("este Windows não permite usar o Hello desta forma")
	}
	blob, err := wrap(s1, password)
	if err != nil {
		return err
	}
	if back, err := unwrap(s2, blob); err != nil || back != password {
		return errors.New("falha ao verificar o Windows Hello")
	}
	return os.WriteFile(blobPath(vaultPath), blob, 0o600)
}

// Get shows the Windows Hello prompt and returns the master password.
func Get(vaultPath string) (string, error) {
	if !Supported() {
		return "", ErrUnsupported
	}
	blob, err := os.ReadFile(blobPath(vaultPath))
	if err != nil {
		return "", errors.New("o Windows Hello não está ativado")
	}
	secret, err := deriveSecret(vaultPath, false)
	if err != nil {
		return "", err
	}
	return unwrap(secret, blob)
}

// Disable forgets the stored password and deletes the Hello key.
func Disable(vaultPath string) {
	_ = os.Remove(blobPath(vaultPath))
	deleteKey(vaultPath)
}
