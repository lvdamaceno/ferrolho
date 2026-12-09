package vault

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TOTPCode returns the current RFC 6238 code and the seconds left in its window.
// seed is a base32 secret or an otpauth://totp/... URI.
func TOTPCode(seed string, now time.Time) (string, int, error) {
	secret, digits, period, h := strings.TrimSpace(seed), 6, 30, sha1.New
	if strings.HasPrefix(strings.ToLower(secret), "otpauth://") {
		u, err := url.Parse(secret)
		if err != nil || u.Host != "totp" {
			return "", 0, errors.New("URI otpauth inválida (só TOTP é suportado)")
		}
		q := u.Query()
		secret = q.Get("secret")
		if v, err := strconv.Atoi(q.Get("digits")); err == nil && (v == 6 || v == 7 || v == 8) {
			digits = v
		}
		if v, err := strconv.Atoi(q.Get("period")); err == nil && v >= 10 && v <= 120 {
			period = v
		}
		switch strings.ToUpper(q.Get("algorithm")) {
		case "SHA256":
			h = sha256.New
		case "SHA512":
			h = sha512.New
		}
	}
	secret = strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "=", "").Replace(secret))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil || len(key) < 10 {
		return "", 0, errors.New("chave TOTP inválida (esperado base32 do app autenticador)")
	}
	return hotp(key, now.Unix()/int64(period), digits, h), period - int(now.Unix()%int64(period)), nil
}

func hotp(key []byte, counter int64, digits int, h func() hash.Hash) string {
	m := hmac.New(h, key)
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(counter))
	m.Write(b[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0xf
	code := (uint32(sum[off]&0x7f)<<24 | uint32(sum[off+1])<<16 | uint32(sum[off+2])<<8 | uint32(sum[off+3]))
	mod := uint32(1)
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, code%mod)
}
