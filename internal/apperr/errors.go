// Package apperr holds the domain errors shared by every layer.
// Lower layers return them, and the handler maps them to HTTP status codes.
package apperr

import "errors"

var (
	// ErrNotFound is returned when a task does not exist (-> 404).
	ErrNotFound = errors.New("task not found")

	// ErrDuplicate is returned when a task title is already taken (-> 409).
	ErrDuplicate = errors.New("task with this title already exists")
)

// InvalidInputError is returned when a request breaks a validation rule (-> 400).
type InvalidInputError struct {
	Message string
}

func (e *InvalidInputError) Error() string { return e.Message }

// NewInvalidInput builds an InvalidInputError with a human-readable message.
func NewInvalidInput(message string) error {
	return &InvalidInputError{Message: message}
}
