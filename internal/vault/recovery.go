package vault

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/crypto/hkdf"

	"github.com/lvdamaceno/ferrolho/internal/shamir"
)

var rb32 = base32.StdEncoding.WithPadding(base32.NoPadding)

const recPrefix = "FRK1"

func recoveryWrapKey(rk []byte) ([]byte, error) {
	key := make([]byte, 32)
	_, err := io.ReadFull(hkdf.New(sha256.New, rk, nil, []byte("ferrolho/recovery/v1")), key)
	return key, err
}

func encodeRecovery(rk []byte) string {
	sum := sha256.Sum256(rk)
	s := rb32.EncodeToString(append(append([]byte{}, rk...), sum[0]))
	var parts []string
	for len(s) > 6 {
		parts = append(parts, s[:6])
		s = s[6:]
	}
	parts = append(parts, s)
	return recPrefix + "-" + strings.Join(parts, "-")
}

func decodeRecovery(s string) ([]byte, error) {
	s = strings.ToUpper(strings.NewReplacer("-", "", " ", "", "\\n", "").Replace(strings.TrimSpace(s)))
	if !strings.HasPrefix(s, recPrefix) {
		return nil, errors.New("chave de recuperação inválida (deve começar com FRK1)")
	}
	raw, err := rb32.DecodeString(strings.TrimPrefix(s, recPrefix))
	if err != nil || len(raw) != 33 {
		return nil, errors.New("chave de recuperação inválida ou incompleta")
	}
	sum := sha256.Sum256(raw[:32])
	if sum[0] != raw[32] {
		return nil, errors.New("chave de recuperação com erro de digitação")
	}
	return raw[:32], nil
}

// CreateRecovery generates a recovery key (shown only once), able to unlock
// the vault if the password or key file is lost. Replaces any previous one.
func (v *Vault) CreateRecovery() (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return "", ErrLocked
	}
	rk := make([]byte, 32)
	if _, err := rand.Read(rk); err != nil {
		return "", err
	}
	defer wipe(rk)
	wk, err := recoveryWrapKey(rk)
	if err != nil {
		return "", err
	}
	defer wipe(wk)
	wrapped, err := seal(wk, v.dek, v.hdr.aad("recovery"))
	if err != nil {
		return "", err
	}
	old := v.hdr.Recovery
	v.hdr.Recovery = wrapped
	v.data.addAudit("recovery", "chave de recuperação criada")
	if err := v.saveLocked(); err != nil {
		v.hdr.Recovery = old
		return "", err
	}
	return encodeRecovery(rk), nil
}

// RemoveRecovery revokes the recovery key.
func (v *Vault) RemoveRecovery() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	old := v.hdr.Recovery
	v.hdr.Recovery = nil
	v.data.addAudit("recovery", "chave de recuperação removida")
	if err := v.saveLocked(); err != nil {
		v.hdr.Recovery = old
		return err
	}
	return nil
}

// HasRecovery reports whether a recovery key exists.
func (v *Vault) HasRecovery() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.hdr.Recovery != nil
}

// OpenWithRecovery unlocks the vault with a recovery key. Set a new password right after.
func OpenWithRecovery(path, recoveryKey string) (*Vault, error) {
	rk, err := decodeRecovery(recoveryKey)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	v := &Vault{path: path}
	if err := json.Unmarshal(raw, &v.hdr); err != nil {
		return nil, fmt.Errorf("arquivo de cofre inválido: %w", err)
	}
	if v.hdr.Recovery == nil {
		return nil, ErrNoRecovery
	}
	wk, err := recoveryWrapKey(rk)
	if err != nil {
		return nil, err
	}
	defer wipe(wk)
	dek, err := open(wk, v.hdr.Recovery, v.hdr.aad("recovery"))
	if err != nil {
		return nil, errors.New("chave de recuperação incorreta")
	}
	return v.finishOpen(dek)
}

// SplitRecovery divides a recovery key into n shares; any k of them rebuild it.
func SplitRecovery(recoveryKey string, n, k int) ([]string, error) {
	rk, err := decodeRecovery(recoveryKey)
	if err != nil {
		return nil, err
	}
	shares, err := shamir.Split(rk, n, k)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(shares))
	for i, sh := range shares {
		sum := sha256.Sum256(sh)
		out[i] = fmt.Sprintf("FRP1-%d-%s", k, rb32.EncodeToString(append(append([]byte{}, sh...), sum[0])))
	}
	return out, nil
}

// CombineRecovery rebuilds the recovery key from at least k shares.
func CombineRecovery(shares []string) (string, error) {
	var raw [][]byte
	for _, s := range shares {
		s = strings.ToUpper(strings.TrimSpace(s))
		parts := strings.SplitN(s, "-", 3)
		if len(parts) != 3 || parts[0] != "FRP1" {
			return "", errors.New("parte inválida (deve começar com FRP1)")
		}
		b, err := rb32.DecodeString(parts[2])
		if err != nil || len(b) < 3 {
			return "", errors.New("parte inválida ou incompleta")
		}
		sum := sha256.Sum256(b[:len(b)-1])
		if sum[0] != b[len(b)-1] {
			return "", errors.New("parte com erro de digitação")
		}
		raw = append(raw, b[:len(b)-1])
	}
	rk, err := shamir.Combine(raw)
	if err != nil {
		return "", err
	}
	if len(rk) != 32 {
		return "", errors.New("partes não correspondem a uma chave de recuperação")
	}
	return encodeRecovery(rk), nil
}
