//go:build darwin && cgo

// Package screenlock reports whether the macOS screen is locked (or the user
// session was switched away), so the vault can lock itself.
package screenlock

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CGSession.h>
#include <CoreFoundation/CoreFoundation.h>

static int screen_locked(void) {
	CFDictionaryRef d = CGSessionCopyCurrentDictionary();
	if (!d) return 0;
	int locked = 0;
	CFBooleanRef b = (CFBooleanRef)CFDictionaryGetValue(d, CFSTR("CGSSessionScreenIsLocked"));
	if (b && CFBooleanGetValue(b)) locked = 1;
	CFBooleanRef on = (CFBooleanRef)CFDictionaryGetValue(d, kCGSessionOnConsoleKey);
	if (on && !CFBooleanGetValue(on)) locked = 1;
	CFRelease(d);
	return locked;
}
*/
import "C"

// Locked reports whether the screen is locked or the session is not on the console.
func Locked() bool { return C.screen_locked() != 0 }
