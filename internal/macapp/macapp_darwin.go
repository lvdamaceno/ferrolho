//go:build darwin && cgo

// Package macapp gives the desktop app a real macOS application run loop.
// Without it, macOS cannot deliver the "reopen" event when the user clicks the
// app again (Finder or Dock), reports "not responding" (error -1712) and never
// brings the interface back. It also puts the app in the Dock, with a Quit entry, and adds the menu bar icon.
package macapp

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
void ferrolhoRunApp(void);
void ferrolhoQuitApp(void);
*/
import "C"

import (
	"runtime"
	"strings"
)

// Menu is what the menu bar icon can do. The functions run on the main thread.
type Menu struct {
	Open     func()
	Lock     func()
	Unlocked func() bool
	// Info returns the summary, one menu line per element. A line starting with a
	// tab goes into a submenu of the previous line.
	Info     func() []string
	Password func() string // new random password for the clipboard
}

var menu Menu

func init() {
	// Cocoa must run on the process main thread: pin the main goroutine to it.
	runtime.LockOSThread()
}

// Available reports whether Run can be used on this platform.
func Available() bool { return true }

// Run starts the macOS run loop on the main thread and blocks until the app
// quits. m.Open is also called when the user clicks the app again or its Dock icon.
func Run(m Menu) {
	menu = m
	C.ferrolhoRunApp()
}

// Quit terminates the application (safe to call from any goroutine).
func Quit() { C.ferrolhoQuitApp() }

//export goFerrolhoReopen
func goFerrolhoReopen() {
	if menu.Open != nil {
		go menu.Open()
	}
}

//export goFerrolhoLock
func goFerrolhoLock() {
	if menu.Lock != nil {
		menu.Lock()
	}
}

//export goFerrolhoUnlocked
func goFerrolhoUnlocked() C.int {
	if menu.Unlocked != nil && menu.Unlocked() {
		return 1
	}
	return 0
}

// The C side frees the strings returned below.

//export goFerrolhoInfo
func goFerrolhoInfo() *C.char {
	if menu.Info == nil {
		return C.CString("")
	}
	return C.CString(strings.Join(menu.Info(), "\n"))
}

//export goFerrolhoPassword
func goFerrolhoPassword() *C.char {
	if menu.Password == nil {
		return C.CString("")
	}
	return C.CString(menu.Password())
}
