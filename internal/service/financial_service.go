package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// FinancialService handles tuition setup, discounts, and payments.
type FinancialService struct {
	uow domain.UnitOfWork
}

func NewFinancialService(uow domain.UnitOfWork) *FinancialService {
	return &FinancialService{uow: uow}
}

// SetupTuition creates or updates the base tuition for a department/stage/year.
// Single-table upsert — no transaction needed.
func (s *FinancialService) SetupTuition(ctx context.Context, dto domain.CreateTuitionDTO) error {
	if err := dto.Validate(); err != nil {
		return fmt.Errorf("validate tuition: %w", err)
	}
	if err := s.uow.Tuitions().Upsert(ctx, dto); err != nil {
		return fmt.Errorf("upsert tuition: %w", err)
	}
	return nil
}

// CreateAndAllocateDiscount creates a discount definition and immediately
// allocates it to a target (student, department, or batch).
// Wrapped in a transaction: both succeed or both fail.
//
// Parameters:
//   - discountDTO: the discount definition (name, type, value)
//   - targetType: "student" | "department" | "batch"
//   - targetID: UUID of the target entity
//
// Returns the discount UUID and allocation UUID.
func (s *FinancialService) CreateAndAllocateDiscount(
	ctx context.Context,
	discountDTO domain.CreateDiscountDTO,
	targetType string,
	targetID uuid.UUID,
) (discountID uuid.UUID, allocationID uuid.UUID, err error) {

	if err := discountDTO.Validate(); err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("validate discount: %w", err)
	}

	allocDTO := domain.AllocateDiscountDTO{
		TargetType: targetType,
		TargetID:   targetID,
	}
	if err := allocDTO.Validate(); err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("validate allocation: %w", err)
	}

	err = s.uow.Do(ctx, func(tx domain.UnitOfWork) error {
		// Step 1: Create the discount definition.
		var createErr error
		discountID, createErr = tx.Discounts().Create(ctx, discountDTO)
		if createErr != nil {
			return fmt.Errorf("create discount: %w", createErr)
		}

		// Step 2: Allocate to the target.
		allocDTO.DiscountID = discountID
		var allocErr error
		allocationID, allocErr = tx.Discounts().Allocate(ctx, allocDTO)
		if allocErr != nil {
			return fmt.Errorf("allocate discount: %w", allocErr)
		}

		return nil
	})

	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return discountID, allocationID, nil
}

// ProcessInstallment records a payment and updates the invoice status.
//
// Business logic (wrapped in transaction):
//  1. Fetch the invoice to validate it exists and is payable.
//  2. Validate the payment amount.
//  3. Record the payment.
//  4. Sum all payments for this invoice.
//  5. Update invoice status: paid (if fully covered), partial (if not).
func (s *FinancialService) ProcessInstallment(
	ctx context.Context,
	invoiceID uuid.UUID,
	amount decimal.Decimal,
	receiptNumber string,
	paymentMethod string,
) (paymentID uuid.UUID, err error) {

	if invoiceID == uuid.Nil {
		return uuid.Nil, domain.NewValidationError("Payment", "invoice_id", "required")
	}
	if amount.LessThanOrEqual(decimal.Zero) {
		return uuid.Nil, domain.NewValidationError("Payment", "amount", "must be positive")
	}
	if receiptNumber == "" {
		return uuid.Nil, domain.NewValidationError("Payment", "receipt_number", "required")
	}

	// Build and validate the full DTO before opening a transaction.
	paymentDTO := domain.CreatePaymentDTO{
		InvoiceID:     invoiceID,
		AmountPaid:    amount,
		PaymentMethod: paymentMethod,
		ReceiptNumber: receiptNumber,
	}
	if err := paymentDTO.Validate(); err != nil {
		return uuid.Nil, fmt.Errorf("validate payment: %w", err)
	}

	err = s.uow.Do(ctx, func(tx domain.UnitOfWork) error {
		// Step 1: Fetch the invoice.
		invoice, fetchErr := tx.Invoices().GetByID(ctx, invoiceID)
		if fetchErr != nil {
			return fmt.Errorf("get invoice: %w", fetchErr)
		}

		// Step 2: Validate invoice is payable.
		if invoice.Status == "paid" {
			return domain.NewValidationError("Payment", "invoice_id", "invoice is already fully paid")
		}
		if invoice.Status == "cancelled" {
			return domain.NewValidationError("Payment", "invoice_id", "cannot pay a cancelled invoice")
		}

		// Step 3: Record the payment.
		var createErr error
		paymentID, createErr = tx.Payments().Create(ctx, paymentDTO)
		if createErr != nil {
			return fmt.Errorf("create payment: %w", createErr)
		}

		// Step 4: Calculate total paid so far.
		totalPaid, sumErr := tx.Payments().SumByInvoice(ctx, invoiceID)
		if sumErr != nil {
			return fmt.Errorf("sum payments: %w", sumErr)
		}

		// Step 5: Determine and update invoice status.
		var newStatus string
		if totalPaid.GreaterThanOrEqual(invoice.NetAmount) {
			newStatus = "paid"
		} else {
			newStatus = "partial"
		}

		if err := tx.Invoices().UpdateStatus(ctx, invoiceID, newStatus); err != nil {
			return fmt.Errorf("update invoice status: %w", err)
		}

		return nil
	})

	if err != nil {
		return uuid.Nil, err
	}
	return paymentID, nil
}

// ListInvoices returns cursor-paginated invoices across all students.
func (s *FinancialService) ListInvoices(
	ctx context.Context,
	filter domain.GlobalInvoiceListFilter,
) (*domain.PageResult[domain.Invoice], error) {
	filter.Normalize()
	result, err := s.uow.Invoices().ListGlobal(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list invoices: %w", err)
	}
	return result, nil
}
