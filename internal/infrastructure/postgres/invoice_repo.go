package postgres

import (
	"context"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// invoiceRepo implements domain.InvoiceRepository using PostgreSQL stored procedures.
type invoiceRepo struct {
	db DBTX
}

// NewInvoiceRepository creates an InvoiceRepository backed by the given DBTX.
func NewInvoiceRepository(db DBTX) domain.InvoiceRepository {
	return &invoiceRepo{db: db}
}

// numericToDecimal converts pgtype.Numeric to shopspring/decimal.
// pgtype.Numeric stores: Int * 10^Exp, which maps directly to decimal.
func numericToDecimal(n pgtype.Numeric) decimal.Decimal {
	if !n.Valid || n.Int == nil {
		return decimal.Zero
	}
	return decimal.NewFromBigInt(n.Int, n.Exp)
}

// decimalToNumeric converts shopspring/decimal to pgtype.Numeric
// for passing as query parameters.
func decimalToNumeric(d decimal.Decimal) pgtype.Numeric {
	coefficient := d.Coefficient()
	exp := d.Exponent()
	return pgtype.Numeric{
		Int:   new(big.Int).Set(coefficient),
		Exp:   exp,
		Valid: true,
	}
}

// Create calls fn_create_invoice(...) and returns the new invoice's UUID.
func (r *invoiceRepo) Create(ctx context.Context, dto domain.CreateInvoiceDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_create_invoice($1, $2, $3, $4)",
		dto.StudentID,
		decimalToNumeric(dto.TotalAmount),
		decimalToNumeric(dto.DiscountAmount),
		dto.AcademicYear,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, mapError(err, "Invoice")
	}
	return id, nil
}

// GetByID calls fn_get_invoice_by_uuid(...) and scans into an Invoice.
func (r *invoiceRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Invoice, error) {
	var inv domain.Invoice
	var totalNum, discountNum, netNum pgtype.Numeric

	err := r.db.QueryRow(ctx,
		"SELECT * FROM fn_get_invoice_by_uuid($1)", id,
	).Scan(
		&inv.ID,
		&inv.StudentID, &inv.StudentName,
		&totalNum, &discountNum, &netNum,
		&inv.Status, &inv.AcademicYear,
		&inv.CreatedAt, &inv.UpdatedAt,
	)
	if err != nil {
		return nil, mapError(err, "Invoice")
	}

	inv.TotalAmount = numericToDecimal(totalNum)
	inv.DiscountAmount = numericToDecimal(discountNum)
	inv.NetAmount = numericToDecimal(netNum)

	return &inv, nil
}

// ListByStudent calls fn_list_invoices_by_student(...) with cursor pagination.
func (r *invoiceRepo) ListByStudent(ctx context.Context, filter domain.InvoiceFilter) (*domain.PageResult[domain.Invoice], error) {
	filter.Normalize()

	limit := filter.PageSize + 1

	rows, err := r.db.Query(ctx,
		"SELECT * FROM fn_list_invoices_by_student($1, $2, $3, $4)",
		filter.StudentID, filter.Cursor, limit, filter.Status,
	)
	if err != nil {
		return nil, mapError(err, "Invoice")
	}
	defer rows.Close()

	invoices := make([]domain.Invoice, 0, filter.PageSize)
	for rows.Next() {
		var inv domain.Invoice
		var totalNum, discountNum, netNum pgtype.Numeric

		if err := rows.Scan(
			&inv.ID,
			&inv.StudentID, &inv.StudentName,
			&totalNum, &discountNum, &netNum,
			&inv.Status, &inv.AcademicYear,
			&inv.CreatedAt, &inv.UpdatedAt,
		); err != nil {
			return nil, mapError(err, "Invoice")
		}

		inv.TotalAmount = numericToDecimal(totalNum)
		inv.DiscountAmount = numericToDecimal(discountNum)
		inv.NetAmount = numericToDecimal(netNum)

		invoices = append(invoices, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err, "Invoice")
	}

	result := &domain.PageResult[domain.Invoice]{
		HasMore: len(invoices) > filter.PageSize,
	}

	if result.HasMore {
		result.Items = invoices[:filter.PageSize]
		lastID := result.Items[filter.PageSize-1].ID
		result.NextCursor = &lastID
	} else {
		result.Items = invoices
	}

	return result, nil
}

// ListGlobal calls fn_list_all_invoices for cross-student invoice listing.
func (r *invoiceRepo) ListGlobal(ctx context.Context, filter domain.GlobalInvoiceListFilter) (*domain.PageResult[domain.Invoice], error) {
	filter.Normalize()

	limit := filter.PageSize + 1

	rows, err := r.db.Query(ctx,
		"SELECT * FROM fn_list_all_invoices($1, $2, $3)",
		filter.Cursor, limit, filter.Status,
	)
	if err != nil {
		return nil, mapError(err, "Invoice")
	}
	defer rows.Close()

	invoices := make([]domain.Invoice, 0, filter.PageSize)
	for rows.Next() {
		var inv domain.Invoice
		var totalNum, discountNum, netNum pgtype.Numeric

		if err := rows.Scan(
			&inv.ID,
			&inv.StudentID, &inv.StudentName,
			&totalNum, &discountNum, &netNum,
			&inv.Status, &inv.AcademicYear,
			&inv.CreatedAt, &inv.UpdatedAt,
		); err != nil {
			return nil, mapError(err, "Invoice")
		}

		inv.TotalAmount = numericToDecimal(totalNum)
		inv.DiscountAmount = numericToDecimal(discountNum)
		inv.NetAmount = numericToDecimal(netNum)

		invoices = append(invoices, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err, "Invoice")
	}

	result := &domain.PageResult[domain.Invoice]{
		HasMore: len(invoices) > filter.PageSize,
	}

	if result.HasMore {
		result.Items = invoices[:filter.PageSize]
		lastID := result.Items[filter.PageSize-1].ID
		result.NextCursor = &lastID
	} else {
		result.Items = invoices
	}

	return result, nil
}

// ApplyDiscount calls fn_apply_discount_to_student(...) and returns
// the new discount_allocation UUID.
func (r *invoiceRepo) ApplyDiscount(ctx context.Context, dto domain.ApplyDiscountDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_apply_discount_to_student($1, $2)",
		dto.StudentID, dto.DiscountID,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, mapError(err, "DiscountAllocation")
	}
	return id, nil
}

// UpdateStatus calls fn_update_invoice_status to change the invoice status.
func (r *invoiceRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	var ok bool
	err := r.db.QueryRow(ctx,
		"SELECT fn_update_invoice_status($1,$2)", id, status,
	).Scan(&ok)
	if err != nil {
		return mapError(err, "Invoice")
	}
	return nil
}
