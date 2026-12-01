package apperr

import "errors"

// ErrInvalidInput is wrapped with the specific reason for any validation failure.
var ErrInvalidInput = errors.New("invalid input")
