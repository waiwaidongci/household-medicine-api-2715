package model

import "errors"

var (
	ErrNotFound     = errors.New("medicine not found")
	ErrInvalidInput = errors.New("invalid input")
)

type storageError struct {
	op  string
	err error
}

func (e *storageError) Error() string {
	return e.op + ": " + e.err.Error()
}

func (e *storageError) Unwrap() error {
	return e.err
}

func WrapStorageError(op string, err error) error {
	return &storageError{op: op, err: err}
}
