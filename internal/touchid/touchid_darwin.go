//go:build darwin && cgo

// Package touchid unlocks the vault with Touch ID (or the Mac login password as
// fallback). The master password is kept in the macOS Keychain and is only
// released after a successful biometric/system authentication.
package touchid

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework LocalAuthentication -framework Security -framework Foundation
#include <stdlib.h>
#include "touchid_darwin.h"
*/
import "C"

import (
	"errors"
	"unsafe"
)

const errLen = 512

func lastErr(buf []C.char) error {
	return errors.New(C.GoString(&buf[0]))
}

// Supported reports whether this build can use Touch ID.
func Supported() bool { return true }

// Enabled reports whether a password is stored for account (no prompt).
func Enabled(account string) bool {
	a := C.CString(account)
	defer C.free(unsafe.Pointer(a))
	return C.tid_exists(a) == 1
}

// Authenticate shows the Touch ID / system password prompt.
func Authenticate(reason string) error {
	r := C.CString(reason)
	defer C.free(unsafe.Pointer(r))
	buf := make([]C.char, errLen)
	if C.tid_authenticate(r, &buf[0], errLen) != 1 {
		return lastErr(buf)
	}
	return nil
}

// Store saves the master password in the Keychain without prompting.
func Store(account, password string) error {
	a, p := C.CString(account), C.CString(password)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(p))
	buf := make([]C.char, errLen)
	if C.tid_store(a, p, &buf[0], errLen) != 1 {
		return lastErr(buf)
	}
	return nil
}

// Enable authenticates and then stores the password.
func Enable(account, password string) error {
	if err := Authenticate("Ativar o desbloqueio do Ferrolho com Touch ID"); err != nil {
		return err
	}
	return Store(account, password)
}

// Get authenticates the user and then returns the stored master password.
func Get(account string) (string, error) {
	if err := Authenticate("Destravar o cofre do Ferrolho"); err != nil {
		return "", err
	}
	a := C.CString(account)
	defer C.free(unsafe.Pointer(a))
	buf := make([]C.char, errLen)
	var out *C.char
	if C.tid_load(a, &out, &buf[0], errLen) != 1 {
		return "", lastErr(buf)
	}
	defer C.free(unsafe.Pointer(out))
	return C.GoString(out), nil
}

// Disable removes the stored password.
func Disable(account string) {
	a := C.CString(account)
	defer C.free(unsafe.Pointer(a))
	C.tid_delete(a)
}
