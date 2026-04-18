package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Tuition defines the base tuition amount for a department/stage/year.
type Tuition struct {
	DepartmentID uuid.UUID       `json:"department_id"`
	StageNumber  int             `json:"stage_number"`
	BaseAmount   decimal.Decimal `json:"base_amount"`
	AcademicYear string          `json:"academic_year"`
}

type CreateTuitionDTO struct {
	DepartmentID uuid.UUID       `json:"department_id"`
	StageNumber  int             `json:"stage_number"`
	BaseAmount   decimal.Decimal `json:"base_amount"`
	AcademicYear string          `json:"academic_year"`
}

func (d *CreateTuitionDTO) Validate() error {
	if d.DepartmentID == uuid.Nil {
		return NewValidationError("Tuition", "department_id", "required")
	}
	if d.StageNumber <= 0 {
		return NewValidationError("Tuition", "stage_number", "must be positive")
	}
	if d.BaseAmount.LessThanOrEqual(decimal.Zero) {
		return NewValidationError("Tuition", "base_amount", "must be positive")
	}
	if d.AcademicYear == "" {
		return NewValidationError("Tuition", "academic_year", "required")
	}
	return nil
}

// Payment represents a single installment against an invoice.
type Payment struct {
	ID            uuid.UUID       `json:"id"`
	InvoiceID     uuid.UUID       `json:"invoice_id"`
	AmountPaid    decimal.Decimal `json:"amount_paid"`
	PaymentMethod string          `json:"payment_method"`
	ReceiptNumber string          `json:"receipt_number"`
	PaymentDate   time.Time       `json:"payment_date"`
}

type CreatePaymentDTO struct {
	InvoiceID     uuid.UUID       `json:"invoice_id"`
	AmountPaid    decimal.Decimal `json:"amount_paid"`
	PaymentMethod string          `json:"payment_method"`
	ReceiptNumber string          `json:"receipt_number"`
}

func (d *CreatePaymentDTO) Validate() error {
	if d.InvoiceID == uuid.Nil {
		return NewValidationError("Payment", "invoice_id", "required")
	}
	if d.AmountPaid.LessThanOrEqual(decimal.Zero) {
		return NewValidationError("Payment", "amount_paid", "must be positive")
	}
	if d.ReceiptNumber == "" {
		return NewValidationError("Payment", "receipt_number", "required")
	}
	valid := map[string]bool{"cash": true, "bank_transfer": true, "online": true, "check": true}
	if d.PaymentMethod == "" {
		d.PaymentMethod = "cash"
	}
	if !valid[d.PaymentMethod] {
		return NewValidationError("Payment", "payment_method", "invalid method")
	}
	return nil
}

// Discount represents a reusable discount definition.
type Discount struct {
	ID           uuid.UUID       `json:"id"`
	Name         string          `json:"name"`
	DiscountType string          `json:"discount_type"` // percentage | fixed_amount
	Value        decimal.Decimal `json:"value"`
}

type CreateDiscountDTO struct {
	Name         string          `json:"name"`
	DiscountType string          `json:"discount_type"`
	Value        decimal.Decimal `json:"value"`
}

func (d *CreateDiscountDTO) Validate() error {
	if len(d.Name) < 2 {
		return NewValidationError("Discount", "name", "min 2 chars")
	}
	if d.DiscountType != "percentage" && d.DiscountType != "fixed_amount" {
		return NewValidationError("Discount", "discount_type", "must be percentage or fixed_amount")
	}
	if d.Value.LessThanOrEqual(decimal.Zero) {
		return NewValidationError("Discount", "value", "must be positive")
	}
	if d.DiscountType == "percentage" && d.Value.GreaterThan(decimal.NewFromInt(100)) {
		return NewValidationError("Discount", "value", "percentage cannot exceed 100")
	}
	return nil
}

// AllocateDiscountDTO links a discount to a target (student, dept, or batch).
type AllocateDiscountDTO struct {
	DiscountID uuid.UUID `json:"discount_id"`
	TargetType string    `json:"target_type"` // student | department | batch
	TargetID   uuid.UUID `json:"target_id"`
}

func (d *AllocateDiscountDTO) Validate() error {
	if d.DiscountID == uuid.Nil {
		return NewValidationError("DiscountAllocation", "discount_id", "required")
	}
	valid := map[string]bool{"student": true, "department": true, "batch": true}
	if !valid[d.TargetType] {
		return NewValidationError("DiscountAllocation", "target_type", "must be student, department, or batch")
	}
	if d.TargetID == uuid.Nil {
		return NewValidationError("DiscountAllocation", "target_id", "required")
	}
	return nil
}
