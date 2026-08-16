package model

import "errors"

var (
	ErrNotFound       = errors.New("medicine not found")
	ErrInvalidInput   = errors.New("invalid input")
	ErrMalformedRecord = errors.New("malformed medicine record")
)
