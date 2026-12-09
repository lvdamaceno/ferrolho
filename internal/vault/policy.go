package vault

import (
	"errors"
	"strings"
	"unicode"
)

// MinPasswordLen is the minimum master password length (in characters).
const MinPasswordLen = 12

var commonWords = []string{
	"password", "senha", "qwerty", "qwertyuiop", "asdfgh", "letmein", "welcome", "admin",
	"iloveyou", "master", "abc123", "123456", "654321", "111111", "000000", "ferrolho",
	"changeme", "trustno1", "dragon", "football", "monkey", "bemvindo", "mudar123",
}

// CheckPassword rejects weak master passwords. It is deliberately simple and
// explainable: length, variety, repetition, sequences and common words.
func CheckPassword(pw string) error {
	r := []rune(pw)
	if len(r) < MinPasswordLen {
		return errors.New("senha mestra fraca: use pelo menos 12 caracteres (de preferência uma frase longa)")
	}
	uniq := map[rune]bool{}
	var lower, upper, digit, other bool
	for _, c := range r {
		uniq[c] = true
		switch {
		case unicode.IsLower(c):
			lower = true
		case unicode.IsUpper(c):
			upper = true
		case unicode.IsDigit(c):
			digit = true
		default:
			other = true
		}
	}
	if len(uniq) < 6 {
		return errors.New("senha mestra fraca: caracteres muito repetidos")
	}
	if isSequence(r) {
		return errors.New("senha mestra fraca: é uma sequência previsível")
	}
	low := strings.ToLower(pw)
	letters := strings.Map(func(c rune) rune {
		if unicode.IsLetter(c) {
			return c
		}
		return -1
	}, low)
	for _, w := range commonWords {
		if low == w || letters == w || (strings.Contains(low, w) && len(r) < 20) {
			return errors.New("senha mestra fraca: contém uma senha muito comum")
		}
	}
	classes := 0
	for _, b := range []bool{lower, upper, digit, other} {
		if b {
			classes++
		}
	}
	if classes < 3 && len(r) < 16 {
		return errors.New("senha mestra fraca: misture maiúsculas, minúsculas, números e símbolos, ou use uma frase com 16+ caracteres")
	}
	return nil
}

func isSequence(r []rune) bool {
	for _, step := range []rune{0, 1, -1} {
		ok := true
		for i := 1; i < len(r); i++ {
			if r[i]-r[i-1] != step {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}
