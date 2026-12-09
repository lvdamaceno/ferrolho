// Package shamir implements Shamir's secret sharing over GF(2^8): a secret is
// split into n shares so that any k of them recover it and fewer reveal nothing.
package shamir

import (
	"crypto/rand"
	"errors"
)

// GF(256) with the AES polynomial x^8+x^4+x^3+x+1.
func mul(a, b byte) byte {
	var p byte
	for i := 0; i < 8; i++ {
		if b&1 != 0 {
			p ^= a
		}
		hi := a & 0x80
		a <<= 1
		if hi != 0 {
			a ^= 0x1b
		}
		b >>= 1
	}
	return p
}

func inv(a byte) byte { // a^254
	r := byte(1)
	for i := 0; i < 254; i++ {
		r = mul(r, a)
	}
	return r
}

// Split returns n shares (each len(secret)+1 bytes; the first byte is the x coordinate).
func Split(secret []byte, n, k int) ([][]byte, error) {
	if k < 2 || n < k || n > 255 || len(secret) == 0 {
		return nil, errors.New("parâmetros inválidos: use 2 <= limite <= total <= 255")
	}
	shares := make([][]byte, n)
	for i := range shares {
		shares[i] = make([]byte, len(secret)+1)
		shares[i][0] = byte(i + 1)
	}
	coef := make([]byte, k)
	for b, s := range secret {
		coef[0] = s
		if _, err := rand.Read(coef[1:]); err != nil {
			return nil, err
		}
		for i := range shares {
			x := shares[i][0]
			// Horner
			y := coef[k-1]
			for j := k - 2; j >= 0; j-- {
				y = mul(y, x) ^ coef[j]
			}
			shares[i][b+1] = y
		}
	}
	return shares, nil
}

// Combine recovers the secret from at least k distinct shares.
func Combine(shares [][]byte) ([]byte, error) {
	if len(shares) < 2 {
		return nil, errors.New("são necessárias pelo menos 2 partes")
	}
	l := len(shares[0])
	seen := map[byte]bool{}
	for _, s := range shares {
		if len(s) != l || l < 2 {
			return nil, errors.New("partes incompatíveis")
		}
		if seen[s[0]] {
			return nil, errors.New("parte repetida")
		}
		seen[s[0]] = true
	}
	out := make([]byte, l-1)
	for b := range out {
		var acc byte
		for i, si := range shares {
			num, den := byte(1), byte(1)
			for j, sj := range shares {
				if i == j {
					continue
				}
				num = mul(num, sj[0])
				den = mul(den, si[0]^sj[0])
			}
			acc ^= mul(si[b+1], mul(num, inv(den)))
		}
		out[b] = acc
	}
	return out, nil
}
