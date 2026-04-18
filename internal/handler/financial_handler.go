package handler

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/haiderbassem/shaabuni/internal/domain"
	"github.com/haiderbassem/shaabuni/internal/service"
)

// FinancialHandler handles HTTP requests for tuitions, payments, and discounts.
type FinancialHandler struct {
	svc *service.FinancialService
}

// NewFinancialHandler creates a FinancialHandler with the given service.
func NewFinancialHandler(svc *service.FinancialService) *FinancialHandler {
	return &FinancialHandler{svc: svc}
}

// =============================================================================
// GET /api/v1/invoices
// =============================================================================

// ListInvoices handles GET /api/v1/invoices
//
// Query parameters:
//
//	?cursor=<uuid>
//	&page_size=20
//	&status=unpaid|partial|paid|overdue|cancelled
func (h *FinancialHandler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	filter := domain.GlobalInvoiceListFilter{}

	if cursorStr := r.URL.Query().Get("cursor"); cursorStr != "" {
		cursor, err := uuid.Parse(cursorStr)
		if err != nil {
			respondError(w, domain.NewValidationError("Query", "cursor", "invalid UUID"))
			return
		}
		filter.Cursor = &cursor
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		var pageSize int
		if _, err := parseIntParam(pageSizeStr, &pageSize); err != nil {
			respondError(w, domain.NewValidationError("Query", "page_size", "must be a number"))
			return
		}
		filter.PageSize = pageSize
	}

	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		filter.Status = &st
	}

	result, err := h.svc.ListInvoices(r.Context(), filter)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// =============================================================================
// POST /api/v1/tuitions
// =============================================================================

type setupTuitionRequest struct {
	DepartmentID uuid.UUID `json:"department_id"`
	StageNumber  int       `json:"stage_number"`
	BaseAmount   string    `json:"base_amount"` // string for decimal precision
	AcademicYear string    `json:"academic_year"`
}

// SetupTuition handles POST /api/v1/tuitions
//
// Request body:
//
//	{
//	  "department_id": "uuid",
//	  "stage_number":  1,
//	  "base_amount":   "1500000.00",
//	  "academic_year": "2025-2026"
//	}
//
// Success: 200 OK (upsert — creates or updates).
func (h *FinancialHandler) SetupTuition(w http.ResponseWriter, r *http.Request) {
	var req setupTuitionRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	baseAmount, err := decimal.NewFromString(req.BaseAmount)
	if err != nil {
		respondError(w, domain.NewValidationError(
			"Tuition", "base_amount", "invalid decimal format: "+req.BaseAmount,
		))
		return
	}

	dto := domain.CreateTuitionDTO{
		DepartmentID: req.DepartmentID,
		StageNumber:  req.StageNumber,
		BaseAmount:   baseAmount,
		AcademicYear: req.AcademicYear,
	}

	if err := h.svc.SetupTuition(r.Context(), dto); err != nil {
		respondError(w, err)
		return
	}

	respondMessage(w, http.StatusOK, "tuition configured successfully")
}

// =============================================================================
// POST /api/v1/payments
// =============================================================================

type processPaymentRequest struct {
	InvoiceID     uuid.UUID `json:"invoice_id"`
	Amount        string    `json:"amount"` // string for decimal precision
	ReceiptNumber string    `json:"receipt_number"`
	PaymentMethod string    `json:"payment_method"` // cash | bank_transfer | online | check
}

// ProcessPayment handles POST /api/v1/payments
//
// Request body:
//
//	{
//	  "invoice_id":     "uuid",
//	  "amount":         "500000.00",
//	  "receipt_number": "REC-2025-001",
//	  "payment_method": "cash"
//	}
//
// Success: 201 Created with payment_id.
// Side effect: Invoice status is automatically updated (partial → paid).
func (h *FinancialHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	var req processPaymentRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		respondError(w, domain.NewValidationError(
			"Payment", "amount", "invalid decimal format: "+req.Amount,
		))
		return
	}

	paymentID, err := h.svc.ProcessInstallment(
		r.Context(),
		req.InvoiceID,
		amount,
		req.ReceiptNumber,
		req.PaymentMethod,
	)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]any{
		"payment_id": paymentID,
		"message":    "payment recorded successfully",
	})
}

// =============================================================================
// POST /api/v1/discounts
// =============================================================================

type createDiscountRequest struct {
	Name         string    `json:"name"`
	DiscountType string    `json:"discount_type"` // percentage | fixed_amount
	Value        string    `json:"value"`          // string for decimal precision
	TargetType   string    `json:"target_type"`    // student | department | batch
	TargetID     uuid.UUID `json:"target_id"`
}

// CreateDiscount handles POST /api/v1/discounts
//
// Request body:
//
//	{
//	  "name":          "Merit Scholarship",
//	  "discount_type": "percentage",
//	  "value":         "25.00",
//	  "target_type":   "student",
//	  "target_id":     "uuid"
//	}
//
// Success: 201 Created with discount_id and allocation_id.
// This atomically creates the discount AND allocates it in one transaction.
func (h *FinancialHandler) CreateDiscount(w http.ResponseWriter, r *http.Request) {
	var req createDiscountRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	value, err := decimal.NewFromString(req.Value)
	if err != nil {
		respondError(w, domain.NewValidationError(
			"Discount", "value", "invalid decimal format: "+req.Value,
		))
		return
	}

	discountDTO := domain.CreateDiscountDTO{
		Name:         req.Name,
		DiscountType: req.DiscountType,
		Value:        value,
	}

	discountID, allocationID, err := h.svc.CreateAndAllocateDiscount(
		r.Context(),
		discountDTO,
		req.TargetType,
		req.TargetID,
	)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]any{
		"discount_id":   discountID,
		"allocation_id": allocationID,
		"message":       "discount created and allocated successfully",
	})
}
