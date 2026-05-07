package callbacksmodels

import "errors"

// ErrNotFound is the canonical missing-target error.
var ErrNotFound = errors.New("firefly/callbacks: not found")
