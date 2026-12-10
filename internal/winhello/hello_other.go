//go:build !windows

package winhello

func Supported() bool                           { return false }
func deriveSecret(string, bool) ([]byte, error) { return nil, ErrUnsupported }
func deleteKey(string)                          {}
