package postgres

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// PostgreSQL error codes (from appendix of PG docs).
const (
	pgUniqueViolation     = "23505" // UNIQUE constraint
	pgForeignKeyViolation = "23503" // FOREIGN KEY constraint
	pgCheckViolation      = "23514" // CHECK constraint
	pgNoDataFound         = "P0002" // RAISE EXCEPTION with P0002
)

// mapError translates a PostgreSQL error into a domain error.
// It handles:
//   - pgx.ErrNoRows           → ErrNotFound
//   - PgError 23505            → ErrDuplicate
//   - PgError 23503            → ErrForeignKey
//   - PgError 23514            → ErrCheckViolation
//   - PgError P0002            → ErrNotFound (from RAISE EXCEPTION)
//   - everything else          → returned as-is
//
// The entity parameter (e.g., "Student", "Invoice") is used for the
// DomainError.Entity field so callers get structured error information.
func mapError(err error, entity string) error {
	if err == nil {
		return nil
	}

	// pgx.ErrNoRows — no result from QueryRow.
	if errors.Is(err, pgx.ErrNoRows) {
		return &domain.DomainError{
			Err:     domain.ErrNotFound,
			Entity:  entity,
			Message: "not found",
		}
	}

	// PostgreSQL-specific errors.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {

		case pgNoDataFound:
			// Extract entity hint from the message if possible.
			// Our stored procedures use: RAISE EXCEPTION '<Entity> not found: <id>'
			msg := pgErr.Message
			return &domain.DomainError{
				Err:     domain.ErrNotFound,
				Entity:  entity,
				Message: msg,
			}

		case pgUniqueViolation:
			field := extractConstraintField(pgErr.ConstraintName)
			return &domain.DomainError{
				Err:     domain.ErrDuplicate,
				Entity:  entity,
				Field:   field,
				Message: fmt.Sprintf("duplicate value on %s", field),
			}

		case pgForeignKeyViolation:
			field := extractConstraintField(pgErr.ConstraintName)
			return &domain.DomainError{
				Err:     domain.ErrForeignKey,
				Entity:  entity,
				Field:   field,
				Message: fmt.Sprintf("referenced entity does not exist: %s", field),
			}

		case pgCheckViolation:
			return &domain.DomainError{
				Err:     domain.ErrCheckViolation,
				Entity:  entity,
				Field:   pgErr.ConstraintName,
				Message: pgErr.Message,
			}
		}
	}

	// Unknown error — wrap with context but don't hide the original.
	return fmt.Errorf("%s repository: %w", strings.ToLower(entity), err)
}

// extractConstraintField attempts to extract a meaningful field name from
// a PostgreSQL constraint name. Convention: "tablename_fieldname_key" or
// "tablename_fieldname_fkey".
//
// Examples:
//
//	"students_public_id_key"       → "public_id"
//	"students_department_id_fkey"  → "department_id"
//	"unknown_format"               → "unknown_format"
func extractConstraintField(constraint string) string {
	if constraint == "" {
		return "unknown"
	}

	// Remove common suffixes.
	name := constraint
	for _, suffix := range []string{"_key", "_fkey", "_pkey", "_check"} {
		name = strings.TrimSuffix(name, suffix)
	}

	// Remove table prefix (everything before first underscore).
	parts := strings.SplitN(name, "_", 2)
	if len(parts) == 2 {
		return parts[1]
	}

	return constraint
}
