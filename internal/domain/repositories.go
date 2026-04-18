package domain

import (
	"context"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// =============================================================================
// Student & Invoice Repositories (existing)
// =============================================================================

type StudentRepository interface {
	Create(ctx context.Context, dto CreateStudentDTO) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Student, error)
	List(ctx context.Context, filter StudentFilter) (*PageResult[Student], error)
	Update(ctx context.Context, id uuid.UUID, dto UpdateStudentDTO) error
	// BulkPromote increments current_stage for students who passed all subjects.
	// Returns the number of students promoted.
	BulkPromote(ctx context.Context, studentIDs []uuid.UUID) (int, error)
}

type InvoiceRepository interface {
	Create(ctx context.Context, dto CreateInvoiceDTO) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Invoice, error)
	ListByStudent(ctx context.Context, filter InvoiceFilter) (*PageResult[Invoice], error)
	ListGlobal(ctx context.Context, filter GlobalInvoiceListFilter) (*PageResult[Invoice], error)
	ApplyDiscount(ctx context.Context, dto ApplyDiscountDTO) (uuid.UUID, error)
	// UpdateStatus changes the invoice status (e.g., unpaid → partial → paid).
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
}

// =============================================================================
// Academic Repositories
// =============================================================================

type SubjectRepository interface {
	Create(ctx context.Context, dto CreateSubjectDTO) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Subject, error)
	ListByDepartment(ctx context.Context, deptID uuid.UUID, stage int) ([]Subject, error)
}

type GradeRepository interface {
	Submit(ctx context.Context, dto SubmitGradeDTO) (uuid.UUID, error)
	GetByStudent(ctx context.Context, studentID uuid.UUID, year string) ([]Grade, error)
	// ListPassedStudentIDs returns UUIDs of students who passed ALL subjects
	// in a given dept/batch/stage/academic year.
	ListPassedStudentIDs(ctx context.Context, deptID, batchID uuid.UUID, stage int, year string) ([]uuid.UUID, error)
}

// =============================================================================
// Financial Repositories
// =============================================================================

type TuitionRepository interface {
	Upsert(ctx context.Context, dto CreateTuitionDTO) error
	GetAmount(ctx context.Context, deptID uuid.UUID, stage int, year string) (decimal.Decimal, error)
}

type PaymentRepository interface {
	Create(ctx context.Context, dto CreatePaymentDTO) (uuid.UUID, error)
	SumByInvoice(ctx context.Context, invoiceID uuid.UUID) (decimal.Decimal, error)
}

type DiscountRepository interface {
	Create(ctx context.Context, dto CreateDiscountDTO) (uuid.UUID, error)
	Allocate(ctx context.Context, dto AllocateDiscountDTO) (uuid.UUID, error)
}

// =============================================================================
// Identity Repositories
// =============================================================================

type EmployeeRepository interface {
	Create(ctx context.Context, dto CreateEmployeeDTO) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Employee, error)
}

type UserRepository interface {
	Create(ctx context.Context, dto CreateUserDTO) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	// GetByUsername fetches a user by username including password hash and roles.
	// Used exclusively for authentication. Returns ErrNotFound if no match.
	GetByUsername(ctx context.Context, username string) (*UserWithRoles, error)
	AssignRole(ctx context.Context, userID, roleID uuid.UUID) error
}
