// Package domain defines the core business types and errors for ShaabUni.
//
// These errors are domain-level abstractions that the repository layer maps
// database-specific errors into. The service layer handles only these errors,
// keeping it completely decoupled from the database implementation.
package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors — use errors.Is() to check.
var (
	// ErrNotFound indicates the requested entity does not exist.
	ErrNotFound = errors.New("entity not found")

	// ErrDuplicate indicates a unique constraint was violated (e.g., duplicate username).
	ErrDuplicate = errors.New("entity already exists")

	// ErrForeignKey indicates a referenced entity does not exist or cannot be deleted.
	ErrForeignKey = errors.New("referenced entity violation")

	// ErrCheckViolation indicates a business rule enforced by CHECK constraint was violated.
	ErrCheckViolation = errors.New("business rule violation")

	// ErrInvalidInput indicates the input failed validation before reaching the database.
	ErrInvalidInput = errors.New("invalid input")

	// ErrUnauthorized indicates an authentication failure (bad credentials, expired token, etc.).
	ErrUnauthorized = errors.New("unauthorized")
)

// DomainError wraps a sentinel error with additional context about which
// entity and field caused the error. This allows the API layer to return
// structured error responses.
//
// Usage:
//
//	return &DomainError{
//	    Err:     ErrNotFound,
//	    Entity:  "Student",
//	    Message: "Student not found: <uuid>",
//	}
type DomainError struct {
	// Err is the underlying sentinel error (ErrNotFound, ErrDuplicate, etc.)
	Err error

	// Entity is the domain entity that caused the error (e.g., "Student", "Invoice").
	Entity string

	// Field is the specific field involved, if applicable (e.g., "username").
	Field string

	// Message is a human-readable description of what went wrong.
	Message string
}

// Error implements the error interface.
func (e *DomainError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s.%s: %s", e.Entity, e.Field, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Entity, e.Message)
}

// Unwrap allows errors.Is() and errors.As() to traverse the error chain.
func (e *DomainError) Unwrap() error {
	return e.Err
}

// NewNotFoundError creates a DomainError for a missing entity.
func NewNotFoundError(entity string, id interface{}) *DomainError {
	return &DomainError{
		Err:     ErrNotFound,
		Entity:  entity,
		Message: fmt.Sprintf("not found: %v", id),
	}
}

// NewDuplicateError creates a DomainError for a unique constraint violation.
func NewDuplicateError(entity, field string, value interface{}) *DomainError {
	return &DomainError{
		Err:     ErrDuplicate,
		Entity:  entity,
		Field:   field,
		Message: fmt.Sprintf("already exists: %v", value),
	}
}

// NewValidationError creates a DomainError for invalid input.
func NewValidationError(entity, field, reason string) *DomainError {
	return &DomainError{
		Err:     ErrInvalidInput,
		Entity:  entity,
		Field:   field,
		Message: reason,
	}
}
