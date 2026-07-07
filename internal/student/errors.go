package student

import "errors"

var (
	ErrNotFound       = errors.New("student not found")
	ErrEmailTaken     = errors.New("student email already exists")
	ErrInvalidPayload = errors.New("invalid student payload")
)
