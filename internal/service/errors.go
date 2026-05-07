package service

import "errors"

// ErrNotFound is returned by services when a requested resource does not exist.
var ErrNotFound = errors.New("not found")

// ErrInvalidStatus is returned when an invalid status transition is attempted.
var ErrInvalidStatus = errors.New("invalid status")
