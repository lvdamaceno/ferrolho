//go:build windows

package winhello

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	ncrypt  = syscall.NewLazyDLL("ncrypt.dll")
	user32  = syscall.NewLazyDLL("user32.dll")
	pOpenSP = ncrypt.NewProc("NCryptOpenStorageProvider")
	pCreate = ncrypt.NewProc("NCryptCreatePersistedKey")
	pOpenK  = ncrypt.NewProc("NCryptOpenKey")
	pSetP   = ncrypt.NewProc("NCryptSetProperty")
	pFinal  = ncrypt.NewProc("NCryptFinalizeKey")
	pSign   = ncrypt.NewProc("NCryptSignHash")
	pDelete = ncrypt.NewProc("NCryptDeleteKey")
	pFree   = ncrypt.NewProc("NCryptFreeObject")
	pFore   = user32.NewProc("GetForegroundWindow")
)

const (
	passportKSP      = "Microsoft Passport Key Storage Provider"
	ncryptOverwrite  = 0x80
	uiProtectKey     = 0x1
	bcryptPadPKCS1   = 0x2
	nteExists        = 0x8009000F
	nteBadKeysetOrNF = 0x80090016
)

type uiPolicy struct {
	version, flags                           uint32
	creationTitle, friendlyName, description *uint16
}

type pkcs1Padding struct{ alg *uint16 }

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func check(op string, r uintptr) error {
	if r == 0 {
		return nil
	}
	return fmt.Errorf("Windows Hello (%s): erro 0x%08X. Confirme que o Windows Hello está configurado em Configurações > Contas > Opções de entrada", op, uint32(r))
}

// Supported: Windows has the Passport key store when Hello can be used. The real
// test is done when enabling (creating the key and signing).
func Supported() bool { return ncrypt.Load() == nil && pOpenSP.Find() == nil }

func keyName(vaultPath string) string {
	return "Ferrolho-" + strings.TrimSuffix(filepath.Base(vaultPath), ".db")
}

func provider() (uintptr, error) {
	var h uintptr
	r, _, _ := pOpenSP.Call(uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(u16(passportKSP))), 0)
	return h, check("provedor", r)
}

func free(h uintptr) {
	if h != 0 {
		pFree.Call(h)
	}
}

func setHWND(key uintptr) {
	hwnd, _, _ := pFore.Call()
	if hwnd != 0 {
		pSetP.Call(key, uintptr(unsafe.Pointer(u16("HWND Handle"))), uintptr(unsafe.Pointer(&hwnd)), unsafe.Sizeof(hwnd), 0)
	}
}

// deriveSecret returns the signature of a fixed challenge (the Hello secret). With
// create set it first (re)creates the key.
func deriveSecret(vaultPath string, create bool) ([]byte, error) {
	prov, err := provider()
	if err != nil {
		return nil, err
	}
	defer free(prov)
	name := u16(keyName(vaultPath))
	var key uintptr
	if create {
		r, _, _ := pCreate.Call(prov, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(u16("RSA"))), uintptr(unsafe.Pointer(name)), 0, ncryptOverwrite)
		if err := check("criar chave", r); err != nil {
			return nil, err
		}
		length := uint32(2048)
		if r, _, _ := pSetP.Call(key, uintptr(unsafe.Pointer(u16("Length"))), uintptr(unsafe.Pointer(&length)), 4, 0); r != 0 {
			free(key)
			return nil, check("tamanho da chave", r)
		}
		pol := uiPolicy{version: 1, flags: uiProtectKey, creationTitle: u16("Ferrolho"), friendlyName: u16("Ferrolho"), description: u16("Destravar o cofre do Ferrolho")}
		pSetP.Call(key, uintptr(unsafe.Pointer(u16("UI Policy"))), uintptr(unsafe.Pointer(&pol)), unsafe.Sizeof(pol), 0)
		setHWND(key)
		if r, _, _ := pFinal.Call(key, 0); r != 0 {
			free(key)
			return nil, check("finalizar chave", r)
		}
	} else {
		r, _, _ := pOpenK.Call(prov, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(name)), 0, 0)
		if err := check("abrir chave", r); err != nil {
			return nil, err
		}
		setHWND(key)
	}
	defer free(key)

	sum := sha256.Sum256([]byte("ferrolho-hello-challenge-v1 " + keyName(vaultPath)))
	pad := pkcs1Padding{alg: u16("SHA256")}
	var n uint32
	r, _, _ := pSign.Call(key, uintptr(unsafe.Pointer(&pad)), uintptr(unsafe.Pointer(&sum[0])), uintptr(len(sum)), 0, 0, uintptr(unsafe.Pointer(&n)), bcryptPadPKCS1)
	if err := check("assinar", r); err != nil {
		return nil, err
	}
	sig := make([]byte, n)
	r, _, _ = pSign.Call(key, uintptr(unsafe.Pointer(&pad)), uintptr(unsafe.Pointer(&sum[0])), uintptr(len(sum)), uintptr(unsafe.Pointer(&sig[0])), uintptr(n), uintptr(unsafe.Pointer(&n)), bcryptPadPKCS1)
	if err := check("assinar", r); err != nil {
		return nil, err
	}
	return sig[:n], nil
}

func deleteKey(vaultPath string) {
	prov, err := provider()
	if err != nil {
		return
	}
	defer free(prov)
	var key uintptr
	if r, _, _ := pOpenK.Call(prov, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(u16(keyName(vaultPath)))), 0, 0); r == 0 {
		pDelete.Call(key, 0) // frees the handle on success
	}
}
