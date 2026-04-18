// Package service contains the application's business logic layer.
//
// Services orchestrate domain operations through the UnitOfWork interface.
// They contain NO database logic — no SQL, no pgx imports, no connection
// management. All data access flows through domain.UnitOfWork.
package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// EnrollmentService handles student enrollment and profile operations.
type EnrollmentService struct {
	uow domain.UnitOfWork
}

func NewEnrollmentService(uow domain.UnitOfWork) *EnrollmentService {
	return &EnrollmentService{uow: uow}
}

// EnrollNewStudent performs the full enrollment workflow as a single atomic
// transaction. If any step fails, ALL changes are rolled back.
//
// Transaction flow:
//  1. Create the student (linked to department + batch).
//  2. If initialDiscountID is provided, apply the discount to the student.
//  3. Generate the initial tuition invoice.
func (s *EnrollmentService) EnrollNewStudent(
	ctx context.Context,
	studentDTO domain.CreateStudentDTO,
	tuitionAmount decimal.Decimal,
	academicYear string,
	initialDiscountID *uuid.UUID,
) (studentID uuid.UUID, invoiceID uuid.UUID, err error) {

	if err := studentDTO.Validate(); err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("validate student: %w", err)
	}
	if tuitionAmount.LessThanOrEqual(decimal.Zero) {
		return uuid.Nil, uuid.Nil, domain.NewValidationError(
			"Enrollment", "tuition_amount", "must be positive",
		)
	}
	if academicYear == "" {
		return uuid.Nil, uuid.Nil, domain.NewValidationError(
			"Enrollment", "academic_year", "required",
		)
	}

	err = s.uow.Do(ctx, func(tx domain.UnitOfWork) error {
		// Step 1: Create the student.
		var createErr error
		studentID, createErr = tx.Students().Create(ctx, studentDTO)
		if createErr != nil {
			return fmt.Errorf("create student: %w", createErr)
		}

		// Step 2: Apply discount if provided.
		if initialDiscountID != nil {
			_, applyErr := tx.Invoices().ApplyDiscount(ctx, domain.ApplyDiscountDTO{
				StudentID:  studentID,
				DiscountID: *initialDiscountID,
			})
			if applyErr != nil {
				return fmt.Errorf("apply discount: %w", applyErr)
			}
		}

		// Step 3: Generate the initial tuition invoice.
		var invoiceErr error
		invoiceID, invoiceErr = tx.Invoices().Create(ctx, domain.CreateInvoiceDTO{
			StudentID:      studentID,
			TotalAmount:    tuitionAmount,
			DiscountAmount: decimal.Zero,
			AcademicYear:   academicYear,
		})
		if invoiceErr != nil {
			return fmt.Errorf("create invoice: %w", invoiceErr)
		}

		return nil // → COMMIT
	})

	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return studentID, invoiceID, nil
}

// StudentDashboard is the enriched response for a student dashboard view.
type StudentDashboard struct {
	Student  *domain.Student  `json:"student"`
	Invoice  *domain.Invoice  `json:"active_invoice,omitempty"`
	Grades   []domain.Grade   `json:"grades,omitempty"`
	Subjects []domain.Subject `json:"subjects,omitempty"`
}

// GetStudentDashboard fetches a comprehensive view: profile, active invoice,
// current subjects, and grades. Read-only — no transaction needed.
func (s *EnrollmentService) GetStudentDashboard(
	ctx context.Context,
	studentID uuid.UUID,
) (*StudentDashboard, error) {

	if studentID == uuid.Nil {
		return nil, domain.NewValidationError("Dashboard", "student_id", "required")
	}

	// 1. Fetch student profile.
	student, err := s.uow.Students().GetByID(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("get student: %w", err)
	}

	dashboard := &StudentDashboard{Student: student}

	// 2. Fetch active (unpaid/partial) invoice.
	unpaidStatus := "unpaid"
	invoices, err := s.uow.Invoices().ListByStudent(ctx, domain.InvoiceFilter{
		StudentID: studentID,
		PageSize:  1,
		Status:    &unpaidStatus,
	})
	if err == nil && len(invoices.Items) > 0 {
		dashboard.Invoice = &invoices.Items[0]
	}

	// 3. Fetch current subjects for the student's stage.
	subjects, err := s.uow.Subjects().ListByDepartment(ctx, student.DepartmentID, student.CurrentStage)
	if err == nil {
		dashboard.Subjects = subjects
	}

	// 4. Fetch grades (current academic year approximated as latest).
	grades, err := s.uow.Grades().GetByStudent(ctx, studentID, "")
	if err == nil {
		dashboard.Grades = grades
	}

	return dashboard, nil
}

// GetStudentProfile fetches a single student by UUID.
func (s *EnrollmentService) GetStudentProfile(
	ctx context.Context,
	studentID uuid.UUID,
) (*domain.Student, error) {
	if studentID == uuid.Nil {
		return nil, domain.NewValidationError("Student", "student_id", "required")
	}
	student, err := s.uow.Students().GetByID(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("get student: %w", err)
	}
	return student, nil
}

// ListStudents returns a cursor-paginated list of students.
func (s *EnrollmentService) ListStudents(
	ctx context.Context,
	filter domain.StudentFilter,
) (*domain.PageResult[domain.Student], error) {
	filter.Normalize()
	return s.uow.Students().List(ctx, filter)
}

// UpdateStudent performs a partial update on a student's profile.
func (s *EnrollmentService) UpdateStudent(
	ctx context.Context,
	studentID uuid.UUID,
	dto domain.UpdateStudentDTO,
) error {
	if studentID == uuid.Nil {
		return domain.NewValidationError("Student", "student_id", "required")
	}
	return s.uow.Students().Update(ctx, studentID, dto)
}
