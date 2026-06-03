package errors

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound              = errors.New("resource not found")
	ErrAlreadyExists        = errors.New("resource already exists")
	ErrInvalidInput         = errors.New("invalid input")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrForbidden            = errors.New("forbidden")
	ErrInternalServer       = errors.New("internal server error")
	ErrBadRequest           = errors.New("bad request")
	ErrConflict             = errors.New("conflict")
	ErrValidationFailed     = errors.New("validation failed")
	ErrInvalidStatus        = errors.New("invalid status")
	ErrInvalidTransition    = errors.New("invalid status transition")
	ErrMissingRequiredField = errors.New("missing required field")
	ErrInvalidFormat        = errors.New("invalid format")
	ErrOutOfRange           = errors.New("value out of range")
	ErrNegativeValue        = errors.New("value cannot be negative")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

type NotFoundError struct {
	Resource string
	ID       uint
}

func (e NotFoundError) Error() string {
	return fmt.Sprintf("%s with id %d not found", e.Resource, e.ID)
}

type AlreadyExistsError struct {
	Resource string
	Field    string
	Value    string
}

func (e AlreadyExistsError) Error() string {
	return fmt.Sprintf("%s with %s '%s' already exists", e.Resource, e.Field, e.Value)
}

type InvalidStatusError struct {
	Resource   string
	Current    string
	Transition string
}

func (e InvalidStatusError) Error() string {
	return fmt.Sprintf("cannot transition %s from '%s' to '%s'", e.Resource, e.Current, e.Transition)
}

type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	result := "validation errors:\n"
	for _, err := range e {
		result += fmt.Sprintf("  - %s\n", err.Error())
	}
	return result
}

func NewNotFoundError(resource string, id uint) error {
	return NotFoundError{Resource: resource, ID: id}
}

func NewAlreadyExistsError(resource, field, value string) error {
	return AlreadyExistsError{Resource: resource, Field: field, Value: value}
}

func NewInvalidStatusError(resource, current, transition string) error {
	return InvalidStatusError{Resource: resource, Current: current, Transition: transition}
}

func NewValidationError(field, message string) error {
	return ValidationError{Field: field, Message: message}
}
