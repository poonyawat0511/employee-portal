// Package apperr holds sentinel errors services return; httpx.FromAppErr maps them to HTTP.
package apperr

import "errors"

var (
	ErrValidation      = errors.New("validation_error")
	ErrNotFound        = errors.New("not_found")
	ErrTooLarge        = errors.New("too_large")
	ErrUnsupportedType = errors.New("unsupported_type")
)
