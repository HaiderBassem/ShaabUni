package domain

import "context"

// UnitOfWork provides a transactional boundary across multiple repositories.
// Use Do() to wrap multi-table operations in a single transaction.
//
//	uow.Do(ctx, func(tx UnitOfWork) error {
//	    tx.Students().Create(ctx, dto)
//	    tx.Invoices().Create(ctx, inv)
//	    return nil // COMMIT
//	})
type UnitOfWork interface {
	// Do executes fn in a transaction. nil → COMMIT, error → ROLLBACK.
	Do(ctx context.Context, fn func(tx UnitOfWork) error) error

	// Core repositories
	Students() StudentRepository
	Invoices() InvoiceRepository

	// Academic repositories
	Subjects() SubjectRepository
	Grades() GradeRepository

	// Financial repositories
	Tuitions() TuitionRepository
	Payments() PaymentRepository
	Discounts() DiscountRepository

	// Identity repositories
	Employees() EmployeeRepository
	Users() UserRepository
}
