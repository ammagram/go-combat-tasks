package task01

import "errors"

var (
	ErrInvalidDevice = errors.New("invalid device")
	ErrAlreadyExists = errors.New("device already exists")
	ErrNotFound      = errors.New("device not found")
)
