package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// =============================================================================
// Domain Models
// =============================================================================

// Invoice represents a fully hydrated student invoice with student info.
// All monetary values use decimal.Decimal for financial precision.
type Invoice struct {
	// ID is the invoice's public UUID (exposed in APIs).
	ID uuid.UUID `json:"id"`

	// Student info (resolved from the JOIN).
	StudentID   uuid.UUID `json:"student_id"`
	StudentName string    `json:"student_name"`

	// Financial fields.
	TotalAmount    decimal.Decimal `json:"total_amount"`
	DiscountAmount decimal.Decimal `json:"discount_amount"`
	NetAmount      decimal.Decimal `json:"net_amount"` // Generated column: total - discount

	// Metadata.
	Status       string `json:"status"` // unpaid, partial, paid, overdue, cancelled
	AcademicYear string `json:"academic_year"`

	// Timestamps.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// =============================================================================
// DTOs
// =============================================================================

// CreateInvoiceDTO holds the input for creating a student invoice.
type CreateInvoiceDTO struct {
	// StudentID is the UUID of the student this invoice belongs to.
	StudentID uuid.UUID `json:"student_id" validate:"required"`

	// TotalAmount is the gross tuition amount.
	TotalAmount decimal.Decimal `json:"total_amount" validate:"required"`

	// DiscountAmount is subtracted from TotalAmount to compute NetAmount.
	// Defaults to 0 if not provided.
	DiscountAmount decimal.Decimal `json:"discount_amount,omitempty"`

	// AcademicYear in format "2025-2026".
	AcademicYear string `json:"academic_year" validate:"required"`
}

// Validate performs business-level validation on the invoice input.
func (d *CreateInvoiceDTO) Validate() error {
	if d.StudentID == uuid.Nil {
		return NewValidationError("Invoice", "student_id", "student ID is required")
	}
	if d.TotalAmount.LessThanOrEqual(decimal.Zero) {
		return NewValidationError("Invoice", "total_amount", "total amount must be positive")
	}
	if d.DiscountAmount.LessThan(decimal.Zero) {
		return NewValidationError("Invoice", "discount_amount", "discount amount cannot be negative")
	}
	if d.DiscountAmount.GreaterThan(d.TotalAmount) {
		return NewValidationError("Invoice", "discount_amount", "discount cannot exceed total amount")
	}
	if len(d.AcademicYear) == 0 {
		return NewValidationError("Invoice", "academic_year", "academic year is required")
	}
	return nil
}

// =============================================================================
// Discount Allocation
// =============================================================================

// ApplyDiscountDTO holds the input for linking a discount to a student.
type ApplyDiscountDTO struct {
	StudentID  uuid.UUID `json:"student_id" validate:"required"`
	DiscountID uuid.UUID `json:"discount_id" validate:"required"`
}

// Validate checks that both IDs are provided.
func (d *ApplyDiscountDTO) Validate() error {
	if d.StudentID == uuid.Nil {
		return NewValidationError("DiscountAllocation", "student_id", "student ID is required")
	}
	if d.DiscountID == uuid.Nil {
		return NewValidationError("DiscountAllocation", "discount_id", "discount ID is required")
	}
	return nil
}

// InvoiceFilter defines filtering and pagination for listing invoices.
type InvoiceFilter struct {
	// StudentID is required — invoices are always listed per student.
	StudentID uuid.UUID `json:"student_id" validate:"required"`

	// Cursor for pagination (last seen invoice UUID).
	Cursor *uuid.UUID `json:"cursor,omitempty"`

	// PageSize is clamped to [1, 100].
	PageSize int `json:"page_size,omitempty"`

	// Optional status filter.
	Status *string `json:"status,omitempty"`
}

// Normalize clamps PageSize to reasonable bounds.
func (f *InvoiceFilter) Normalize() {
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
}

// GlobalInvoiceListFilter lists invoices across all students (admin/accountant views).
type GlobalInvoiceListFilter struct {
	Cursor   *uuid.UUID `json:"cursor,omitempty"`
	PageSize int        `json:"page_size,omitempty"`
	Status   *string    `json:"status,omitempty"`
}

// Normalize clamps PageSize for global invoice listing.
func (f *GlobalInvoiceListFilter) Normalize() {
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
}
