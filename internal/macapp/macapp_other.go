//go:build !(darwin && cgo)

// Package macapp is only functional on macOS (with cgo); elsewhere it is a stub.
package macapp

func Available() bool { return false }

// Menu mirrors the macOS menu bar actions; unused elsewhere.
type Menu struct {
	Open     func()
	Lock     func()
	Unlocked func() bool
	Info     func() []string
	Password func() string
}

func Run(Menu) {}
func Quit()    {}
