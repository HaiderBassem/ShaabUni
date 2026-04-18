package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// =============================================================================
// TuitionRepository
// =============================================================================

type tuitionRepo struct{ db DBTX }

func NewTuitionRepository(db DBTX) domain.TuitionRepository {
	return &tuitionRepo{db: db}
}

func (r *tuitionRepo) Upsert(ctx context.Context, dto domain.CreateTuitionDTO) error {
	if err := dto.Validate(); err != nil {
		return err
	}
	_, err := r.db.Exec(ctx,
		"SELECT fn_upsert_tuition($1,$2,$3,$4)",
		dto.DepartmentID, dto.StageNumber,
		decimalToNumeric(dto.BaseAmount), dto.AcademicYear,
	)
	if err != nil {
		return mapError(err, "Tuition")
	}
	return nil
}

func (r *tuitionRepo) GetAmount(ctx context.Context, deptID uuid.UUID, stage int, year string) (decimal.Decimal, error) {
	var numVal pgtype.Numeric
	err := r.db.QueryRow(ctx,
		"SELECT fn_get_tuition_amount($1,$2,$3)",
		deptID, stage, year,
	).Scan(&numVal)
	if err != nil {
		return decimal.Zero, mapError(err, "Tuition")
	}
	return numericToDecimal(numVal), nil
}

// =============================================================================
// PaymentRepository
// =============================================================================

type paymentRepo struct{ db DBTX }

func NewPaymentRepository(db DBTX) domain.PaymentRepository {
	return &paymentRepo{db: db}
}

func (r *paymentRepo) Create(ctx context.Context, dto domain.CreatePaymentDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_create_payment($1,$2,$3,$4)",
		dto.InvoiceID, decimalToNumeric(dto.AmountPaid),
		dto.PaymentMethod, dto.ReceiptNumber,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, mapError(err, "Payment")
	}
	return id, nil
}

func (r *paymentRepo) SumByInvoice(ctx context.Context, invoiceID uuid.UUID) (decimal.Decimal, error) {
	var numVal pgtype.Numeric
	err := r.db.QueryRow(ctx,
		"SELECT fn_sum_payments_by_invoice($1)", invoiceID,
	).Scan(&numVal)
	if err != nil {
		return decimal.Zero, mapError(err, "Payment")
	}
	return numericToDecimal(numVal), nil
}

// =============================================================================
// DiscountRepository
// =============================================================================

type discountRepo struct{ db DBTX }

func NewDiscountRepository(db DBTX) domain.DiscountRepository {
	return &discountRepo{db: db}
}

func (r *discountRepo) Create(ctx context.Context, dto domain.CreateDiscountDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_create_discount($1,$2,$3)",
		dto.Name, dto.DiscountType, decimalToNumeric(dto.Value),
	).Scan(&id)
	if err != nil {
		return uuid.Nil, mapError(err, "Discount")
	}
	return id, nil
}

func (r *discountRepo) Allocate(ctx context.Context, dto domain.AllocateDiscountDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_allocate_discount($1,$2,$3)",
		dto.DiscountID, dto.TargetType, dto.TargetID,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, mapError(err, "DiscountAllocation")
	}
	return id, nil
}
