package screenlock

import "testing"

func TestLockedDoesNotPanic(t *testing.T) { _ = Locked() }
