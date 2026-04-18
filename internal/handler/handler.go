// Package handler provides HTTP handlers for the ShaabUni API.
//
// Handlers are intentionally "thin" — their only job is:
//  1. Parse the HTTP request (URL params, JSON body, query strings).
//  2. Call the service layer.
//  3. Format and write the HTTP response.
//
// NO business logic, NO database logic, NO transaction management.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// =============================================================================
// JSON Response Helpers
// =============================================================================

// APIResponse is the standard envelope for all successful API responses.
type APIResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

// APIError is the standard envelope for error responses.
type APIError struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
}

// respondJSON writes a JSON response with the given status code.
// It sets Content-Type and encodes data into the APIResponse envelope.
func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	resp := APIResponse{
		Success: status >= 200 && status < 300,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

// respondMessage writes a JSON response with a message and no data.
func respondMessage(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	resp := APIResponse{
		Success: status >= 200 && status < 300,
		Message: message,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

// respondError maps domain errors to HTTP status codes and writes
// a structured error response.
//
// Mapping:
//
//	ErrInvalidInput   → 400 Bad Request
//	ErrNotFound       → 404 Not Found
//	ErrDuplicate      → 409 Conflict
//	ErrCheckViolation → 422 Unprocessable Entity
//	ErrForeignKey     → 422 Unprocessable Entity
//	unknown           → 500 Internal Server Error (logged, not exposed)
func respondError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// Try to extract a structured DomainError.
	var domErr *domain.DomainError
	if errors.As(err, &domErr) {
		status := mapDomainErrorToStatus(domErr.Err)
		w.WriteHeader(status)

		apiErr := APIError{
			Success: false,
			Error:   domErr.Message,
			Field:   domErr.Field,
			Code:    errorCode(domErr.Err),
		}
		json.NewEncoder(w).Encode(apiErr) //nolint:errcheck
		return
	}

	// Check for wrapped sentinel errors (e.g., fmt.Errorf("...: %w", ErrNotFound)).
	status := http.StatusInternalServerError
	code := "INTERNAL_ERROR"
	message := "an internal error occurred"

	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		code = "UNAUTHORIZED"
		message = err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		code = "NOT_FOUND"
		message = err.Error()
	case errors.Is(err, domain.ErrDuplicate):
		status = http.StatusConflict
		code = "DUPLICATE"
		message = err.Error()
	case errors.Is(err, domain.ErrInvalidInput):
		status = http.StatusBadRequest
		code = "INVALID_INPUT"
		message = err.Error()
	case errors.Is(err, domain.ErrCheckViolation):
		status = http.StatusUnprocessableEntity
		code = "BUSINESS_RULE_VIOLATION"
		message = err.Error()
	case errors.Is(err, domain.ErrForeignKey):
		status = http.StatusUnprocessableEntity
		code = "REFERENCE_ERROR"
		message = err.Error()
	default:
		// Unknown error — log it but don't expose internals.
		slog.Error("unhandled error", "error", err)
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIError{ //nolint:errcheck
		Success: false,
		Error:   message,
		Code:    code,
	})
}

// mapDomainErrorToStatus converts a sentinel domain error to an HTTP status code.
func mapDomainErrorToStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrDuplicate):
		return http.StatusConflict
	case errors.Is(err, domain.ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrCheckViolation):
		return http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrForeignKey):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// errorCode returns a machine-readable error code string for API consumers.
func errorCode(err error) string {
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		return "UNAUTHORIZED"
	case errors.Is(err, domain.ErrNotFound):
		return "NOT_FOUND"
	case errors.Is(err, domain.ErrDuplicate):
		return "DUPLICATE"
	case errors.Is(err, domain.ErrInvalidInput):
		return "INVALID_INPUT"
	case errors.Is(err, domain.ErrCheckViolation):
		return "BUSINESS_RULE_VIOLATION"
	case errors.Is(err, domain.ErrForeignKey):
		return "REFERENCE_ERROR"
	default:
		return "INTERNAL_ERROR"
	}
}

// =============================================================================
// Request Decoding
// =============================================================================

// decodeJSON reads and decodes the request body into dst.
// Returns an ErrInvalidInput domain error if decoding fails.
func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return domain.NewValidationError("Request", "body", "request body is required")
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return &domain.DomainError{
			Err:     domain.ErrInvalidInput,
			Entity:  "Request",
			Field:   "body",
			Message: "invalid JSON: " + err.Error(),
		}
	}
	return nil
}
