//go:build !(darwin && cgo)

// Package macapp is only functional on macOS (with cgo); elsewhere it is a stub.
package macapp

func Available() bool { return false }
func Run(func())      {}
func Quit()           {}
