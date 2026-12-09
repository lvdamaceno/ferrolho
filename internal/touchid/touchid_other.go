//go:build !(darwin && cgo)

// Package touchid is only functional on macOS (with cgo); elsewhere it is a stub.
package touchid

func Supported() bool             { return false }
func Enabled(string) bool         { return false }
func Authenticate(string) error   { return ErrUnsupported }
func Store(string, string) error  { return ErrUnsupported }
func Enable(string, string) error { return ErrUnsupported }
func Get(string) (string, error)  { return "", ErrUnsupported }
func Disable(string)              {}
