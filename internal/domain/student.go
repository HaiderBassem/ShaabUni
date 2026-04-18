package domain

import (
	"time"

	"github.com/google/uuid"
)

// =============================================================================
// Domain Models
// =============================================================================

// Student represents a fully hydrated student entity as returned by the
// repository. All IDs are UUIDs — the service layer never sees BIGINT.
type Student struct {
	// ID is the student's public UUID (exposed in APIs).
	ID uuid.UUID `json:"id"`

	// Department info (resolved from the JOIN).
	DepartmentID   uuid.UUID `json:"department_id"`
	DepartmentName string    `json:"department_name"`

	// Batch info (resolved from the JOIN).
	BatchID   uuid.UUID `json:"batch_id"`
	BatchYear int       `json:"batch_year"`

	// Student fields.
	FullName     string `json:"full_name"`
	CurrentStage int    `json:"current_stage"`
	Status       string `json:"status"`

	// Timestamps.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// =============================================================================
// DTOs (Data Transfer Objects)
// =============================================================================

// CreateStudentDTO holds the input required to create a new student.
// All fields are required unless noted otherwise.
type CreateStudentDTO struct {
	// DepartmentID is the UUID of the department to enroll the student in.
	DepartmentID uuid.UUID `json:"department_id" validate:"required"`

	// BatchID is the UUID of the enrollment batch.
	BatchID uuid.UUID `json:"batch_id" validate:"required"`

	// FullName is the student's full name.
	FullName string `json:"full_name" validate:"required,min=2,max=255"`

	// CurrentStage defaults to 1 if not provided.
	CurrentStage int `json:"current_stage,omitempty"`
}

// Validate performs basic validation on the DTO before it reaches the database.
// The stored procedure performs additional validation (e.g., stage within range).
func (d *CreateStudentDTO) Validate() error {
	if d.DepartmentID == uuid.Nil {
		return NewValidationError("Student", "department_id", "department ID is required")
	}
	if d.BatchID == uuid.Nil {
		return NewValidationError("Student", "batch_id", "batch ID is required")
	}
	if len(d.FullName) < 2 {
		return NewValidationError("Student", "full_name", "name must be at least 2 characters")
	}
	if len(d.FullName) > 255 {
		return NewValidationError("Student", "full_name", "name must be at most 255 characters")
	}
	// Default stage to 1 if not set
	if d.CurrentStage <= 0 {
		d.CurrentStage = 1
	}
	return nil
}

// UpdateStudentDTO holds optional fields for partial student updates.
// Pointer fields: nil = "don't change", non-nil = "update to this value".
type UpdateStudentDTO struct {
	FullName     *string    `json:"full_name,omitempty"`
	CurrentStage *int       `json:"current_stage,omitempty"`
	Status       *string    `json:"status,omitempty"`
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	BatchID      *uuid.UUID `json:"batch_id,omitempty"`
}

// Validate checks that at least one field is set and values are reasonable.
func (d *UpdateStudentDTO) Validate() error {
	if d.FullName == nil && d.CurrentStage == nil && d.Status == nil &&
		d.DepartmentID == nil && d.BatchID == nil {
		return NewValidationError("Student", "", "at least one field must be provided for update")
	}
	if d.FullName != nil && len(*d.FullName) < 2 {
		return NewValidationError("Student", "full_name", "name must be at least 2 characters")
	}
	if d.Status != nil {
		validStatuses := map[string]bool{
			"active": true, "inactive": true, "suspended": true, "graduated": true,
		}
		if !validStatuses[*d.Status] {
			return NewValidationError("Student", "status", "invalid status: "+*d.Status)
		}
	}
	return nil
}

// =============================================================================
// Query Filters & Pagination
// =============================================================================

// StudentFilter defines the filtering and pagination options for listing students.
// Uses cursor-based pagination with UUID v7 (time-ordered) for optimal performance.
type StudentFilter struct {
	// Cursor is the last seen student UUID from the previous page.
	// Pass nil for the first page.
	Cursor *uuid.UUID `json:"cursor,omitempty"`

	// PageSize is the number of results to return. Clamped to [1, 100].
	PageSize int `json:"page_size,omitempty"`

	// Optional filters — nil means "no filter".
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	BatchID      *uuid.UUID `json:"batch_id,omitempty"`
	Status       *string    `json:"status,omitempty"`

	// NameSearch matches full_name with ILIKE (partial, case-insensitive).
	NameSearch *string `json:"name_search,omitempty"`

	// Stage filters students where current_stage equals this value.
	Stage *int `json:"stage,omitempty"`
}

// Normalize clamps PageSize to reasonable bounds and sets defaults.
func (f *StudentFilter) Normalize() {
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
}

// PageResult is a generic container for cursor-based paginated results.
// T is the entity type (e.g., Student, Invoice).
type PageResult[T any] struct {
	// Items contains up to PageSize entities.
	Items []T `json:"items"`

	// NextCursor is the cursor to use for fetching the next page.
	// Nil if there are no more results.
	NextCursor *uuid.UUID `json:"next_cursor,omitempty"`

	// HasMore indicates whether there are more results beyond this page.
	HasMore bool `json:"has_more"`
}
