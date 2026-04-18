package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/haiderbassem/shaabuni/internal/domain"
	"github.com/haiderbassem/shaabuni/internal/service"
)

// EnrollmentHandler handles HTTP requests for the enrollment workflow.
// It delegates all business logic to the EnrollmentService.
type EnrollmentHandler struct {
	svc *service.EnrollmentService
}

// NewEnrollmentHandler creates an EnrollmentHandler with the given service.
func NewEnrollmentHandler(svc *service.EnrollmentService) *EnrollmentHandler {
	return &EnrollmentHandler{svc: svc}
}

// =============================================================================
// Request / Response types
// =============================================================================

// enrollRequest is the JSON body for POST /api/v1/enroll.
type enrollRequest struct {
	DepartmentID uuid.UUID `json:"department_id"`
	BatchID      uuid.UUID `json:"batch_id"`
	FullName     string    `json:"full_name"`
	CurrentStage int       `json:"current_stage,omitempty"`
	TuitionAmount string   `json:"tuition_amount"` // string for decimal precision
	AcademicYear string    `json:"academic_year"`
	DiscountID   *uuid.UUID `json:"discount_id,omitempty"`
}

// enrollResponse is the JSON response for a successful enrollment.
type enrollResponse struct {
	StudentID uuid.UUID `json:"student_id"`
	InvoiceID uuid.UUID `json:"invoice_id"`
	Message   string    `json:"message"`
}

// =============================================================================
// Handlers
// =============================================================================

// Enroll handles POST /api/v1/enroll
//
// Request body:
//
//	{
//	  "department_id": "uuid",
//	  "batch_id":      "uuid",
//	  "full_name":     "Ahmed Ali",
//	  "current_stage": 1,
//	  "tuition_amount": "1500000.00",
//	  "academic_year": "2025-2026",
//	  "discount_id":   "uuid"         // optional
//	}
//
// Success: 201 Created with student_id and invoice_id.
// Errors:  400 (bad JSON), 404 (dept/batch not found), 409 (duplicate), 422 (rule violation).
func (h *EnrollmentHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	var req enrollRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	// Parse the tuition amount from string to decimal.
	tuitionAmount, err := decimal.NewFromString(req.TuitionAmount)
	if err != nil {
		respondError(w, domain.NewValidationError(
			"Enrollment", "tuition_amount", "invalid decimal format: "+req.TuitionAmount,
		))
		return
	}

	// Build the student DTO.
	studentDTO := domain.CreateStudentDTO{
		DepartmentID: req.DepartmentID,
		BatchID:      req.BatchID,
		FullName:     req.FullName,
		CurrentStage: req.CurrentStage,
	}

	// Call the service — this runs the entire enrollment in one transaction.
	studentID, invoiceID, err := h.svc.EnrollNewStudent(
		r.Context(),
		studentDTO,
		tuitionAmount,
		req.AcademicYear,
		req.DiscountID,
	)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, enrollResponse{
		StudentID: studentID,
		InvoiceID: invoiceID,
		Message:   "student enrolled successfully",
	})
}
