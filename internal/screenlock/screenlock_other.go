//go:build !(darwin && cgo)

package screenlock

// Locked is not implemented on this platform; the server still locks after
// sleep/suspend by detecting a wall-clock jump.
func Locked() bool { return false }
