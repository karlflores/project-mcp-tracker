package service

import "errors"

// ErrNotFound is returned by services when a requested resource does not exist.
var ErrNotFound = errors.New("not found")

// ErrInvalidStatus is returned when an invalid status transition is attempted.
var ErrInvalidStatus = errors.New("invalid status")

// ErrDuplicateProjectName is returned when a project with the given name already exists.
var ErrDuplicateProjectName = errors.New("project with this name already exists")
