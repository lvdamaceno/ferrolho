package touchid

import "errors"

// ErrUnsupported is returned on platforms without Touch ID support.
var ErrUnsupported = errors.New("Touch ID só está disponível no macOS")
