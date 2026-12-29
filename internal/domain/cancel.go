package domain

import "errors"

// ErrCancelled represents a verified runtime acknowledgement, never a transport error.
var ErrCancelled = errors.New("cancelled")
