//go:build darwin && cgo

// Package macapp gives the desktop app a real macOS application run loop.
// Without it, macOS cannot deliver the "reopen" event when the user clicks the
// app again (Finder or Dock), reports "not responding" (error -1712) and never
// brings the interface back. It also puts the app in the Dock, with a Quit entry.
package macapp

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
void ferrolhoRunApp(void);
void ferrolhoQuitApp(void);
*/
import "C"

import "runtime"

var onReopen func()

func init() {
	// Cocoa must run on the process main thread: pin the main goroutine to it.
	runtime.LockOSThread()
}

// Available reports whether Run can be used on this platform.
func Available() bool { return true }

// Run starts the macOS run loop on the main thread and blocks until the app
// quits. reopen is called when the user clicks the app again or its Dock icon.
func Run(reopen func()) {
	onReopen = reopen
	C.ferrolhoRunApp()
}

// Quit terminates the application (safe to call from any goroutine).
func Quit() { C.ferrolhoQuitApp() }

//export goFerrolhoReopen
func goFerrolhoReopen() {
	if onReopen != nil {
		go onReopen()
	}
}
