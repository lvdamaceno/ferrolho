//go:build !windows

// Package wintray is only functional on Windows; elsewhere it is a stub.
package wintray

func Available() bool { return false }
func Run(_, _ func()) {}
func Quit()           {}
