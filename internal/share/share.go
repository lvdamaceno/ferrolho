// Package share implements end-to-end encrypted hand-off of a single secret:
// the receiver publishes an address (an X25519 public key), the sender seals a
// secret to it, and only the receiver's Ferrolho can open it. No shared
// password is ever needed.
//
// Sealing: ephemeral X25519 key -> shared secret -> HKDF-SHA256 -> 256-bit key
// -> XChaCha20-Poly1305. The header (magic, ephemeral and recipient public
// keys) is authenticated as additional data.
package share

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/hkdf"
)

const (
	addrPrefix = "ferrolho1"
	magic      = "FRS1"
	armorBegin = "-----BEGIN FERROLHO SECRET-----"
	armorEnd   = "-----END FERROLHO SECRET-----"
	maxPayload = 1 << 20
)

// MaxArmoredSize é o maior texto cifrado aceito: cabeçalho, nonce e tag de
// autenticação somados à carga máxima, em Base64 (4/3), mais quebras de linha (inclusive CRLF)
// a cada 64 caracteres e os delimitadores, com pequena folga para espaços.
const MaxArmoredSize = ((len(magic)+32+24+maxPayload+16+2)/3*4)*66/64 + len(armorBegin) + len(armorEnd) + 1024

// ErrTooLarge indica que o arquivo cifrado excede o limite do formato.
var ErrTooLarge = errors.New("arquivo cifrado grande demais para uma mensagem do Ferrolho (limite de cerca de 1,4 MiB)")

// ReadLimited lê no máximo MaxArmoredSize bytes de r e falha se houver mais.
func ReadLimited(r io.Reader) (string, error) {
	b, err := io.ReadAll(io.LimitReader(r, int64(MaxArmoredSize)+1))
	if err != nil {
		return "", err
	}
	if len(b) > MaxArmoredSize {
		return "", ErrTooLarge
	}
	return string(b), nil
}

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// ErrNotForYou means the message was not sealed to this key (or was tampered with).
var ErrNotForYou = errors.New("não foi possível abrir: este arquivo não foi feito para o seu endereço, ou foi alterado")

// Payload is what the sender puts inside the sealed message.
type Payload struct {
	Name  string    `json:"name"`
	Value string    `json:"value"`
	Note  string    `json:"note,omitempty"`
	At    time.Time `json:"at"`
}

// NewKey returns a fresh X25519 private key (32 bytes).
func NewKey() ([]byte, error) {
	k := make([]byte, 32)
	_, err := rand.Read(k)
	return k, err
}

func publicOf(priv []byte) ([]byte, error) { return curve25519.X25519(priv, curve25519.Basepoint) }

// Address is the shareable (public) address for a private key.
func Address(priv []byte) (string, error) {
	pub, err := publicOf(priv)
	if err != nil {
		return "", err
	}
	return encodeAddr(pub), nil
}

func encodeAddr(pub []byte) string {
	sum := sha256.Sum256(pub)
	return addrPrefix + strings.ToLower(b32.EncodeToString(append(append([]byte{}, pub...), sum[:2]...)))
}

func decodeAddr(a string) ([]byte, error) {
	a = strings.ToLower(strings.Join(strings.Fields(a), ""))
	if !strings.HasPrefix(a, addrPrefix) {
		return nil, errors.New("endereço inválido (deve começar com ferrolho1)")
	}
	raw, err := b32.DecodeString(strings.ToUpper(strings.TrimPrefix(a, addrPrefix)))
	if err != nil || len(raw) != 34 {
		return nil, errors.New("endereço inválido ou incompleto: confira se foi copiado inteiro")
	}
	pub, sum := raw[:32], raw[32:]
	want := sha256.Sum256(pub)
	if !bytes.Equal(sum, want[:2]) {
		return nil, errors.New("endereço inválido: erro de digitação ou cópia incompleta")
	}
	return pub, nil
}

// Fingerprint is a short code (e.g. "7K2M-9QX4") to confirm an address by voice.
func Fingerprint(address string) (string, error) {
	pub, err := decodeAddr(address)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(pub)
	s := b32.EncodeToString(sum[:])[:8]
	return s[:4] + "-" + s[4:], nil
}

func deriveKey(shared, ephPub, rcptPub []byte) ([]byte, error) {
	salt := append(append([]byte{}, ephPub...), rcptPub...)
	key := make([]byte, chacha20poly1305.KeySize)
	_, err := io.ReadFull(hkdf.New(sha256.New, shared, salt, []byte("ferrolho/send/v1")), key)
	return key, err
}

// Seal encrypts p for the holder of address and returns armored text that can
// be saved to a file or pasted into a message.
func Seal(address string, p Payload) (string, error) {
	rcpt, err := decodeAddr(address)
	if err != nil {
		return "", err
	}
	if p.Value == "" {
		return "", errors.New("o segredo está vazio")
	}
	p.At = time.Now().UTC()
	plain, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	if len(plain) > maxPayload {
		return "", errors.New("segredo grande demais (máximo 1 MiB)")
	}
	eph, err := NewKey()
	if err != nil {
		return "", err
	}
	ephPub, err := publicOf(eph)
	if err != nil {
		return "", err
	}
	shared, err := curve25519.X25519(eph, rcpt)
	if err != nil {
		return "", err
	}
	key, err := deriveKey(shared, ephPub, rcpt)
	if err != nil {
		return "", err
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	hdr := append(append([]byte(magic), ephPub...), rcpt...)
	blob := append(append(append([]byte{}, hdr[:len(magic)+32]...), nonce...), aead.Seal(nil, nonce, plain, hdr)...)
	return armor(blob), nil
}

// Open decrypts armored text with the receiver's private key.
func Open(priv []byte, text string) (*Payload, error) {
	if len(text) > MaxArmoredSize {
		return nil, ErrTooLarge
	}
	blob, err := unarmor(text)
	if err != nil {
		return nil, err
	}
	if len(blob) < len(magic)+32+chacha20poly1305.NonceSizeX+chacha20poly1305.Overhead || string(blob[:len(magic)]) != magic {
		return nil, errors.New("arquivo inválido (não parece um segredo do Ferrolho)")
	}
	ephPub := blob[len(magic) : len(magic)+32]
	nonce := blob[len(magic)+32 : len(magic)+32+chacha20poly1305.NonceSizeX]
	ct := blob[len(magic)+32+chacha20poly1305.NonceSizeX:]
	rcpt, err := publicOf(priv)
	if err != nil {
		return nil, err
	}
	shared, err := curve25519.X25519(priv, ephPub)
	if err != nil {
		return nil, ErrNotForYou
	}
	key, err := deriveKey(shared, ephPub, rcpt)
	if err != nil {
		return nil, err
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	hdr := append(append([]byte(magic), ephPub...), rcpt...)
	plain, err := aead.Open(nil, nonce, ct, hdr)
	if err != nil {
		return nil, ErrNotForYou
	}
	var p Payload
	if err := json.Unmarshal(plain, &p); err != nil {
		return nil, fmt.Errorf("conteúdo inválido: %w", err)
	}
	return &p, nil
}

func armor(blob []byte) string {
	enc := base64.StdEncoding.EncodeToString(blob)
	var b strings.Builder
	b.WriteString(armorBegin + "\n")
	for len(enc) > 64 {
		b.WriteString(enc[:64] + "\n")
		enc = enc[64:]
	}
	b.WriteString(enc + "\n" + armorEnd + "\n")
	return b.String()
}

func unarmor(text string) ([]byte, error) {
	i, j := strings.Index(text, armorBegin), strings.Index(text, armorEnd)
	if i < 0 || j < i {
		return nil, errors.New("arquivo inválido (não parece um segredo do Ferrolho)")
	}
	body := strings.Join(strings.Fields(text[i+len(armorBegin):j]), "")
	return base64.StdEncoding.DecodeString(body)
}
