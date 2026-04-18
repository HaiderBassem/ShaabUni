package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// unitOfWork implements domain.UnitOfWork.
//
// It has two modes:
//  1. Root mode (db = pool): repositories run in auto-commit.
//     Calling Do() begins a real transaction.
//  2. Transaction mode (db = tx): repositories share the same tx.
//     Created internally by Do() — never exposed directly.
type unitOfWork struct {
	pool *pgxpool.Pool
	db   DBTX
}

// Compile-time check: unitOfWork must satisfy domain.UnitOfWork.
var _ domain.UnitOfWork = (*unitOfWork)(nil)

// NewUnitOfWork creates a root UnitOfWork backed by the connection pool.
// Repositories obtained from this instance use auto-commit (one tx per query).
// Use Do() to wrap multiple operations in a single transaction.
func NewUnitOfWork(pool *pgxpool.Pool) domain.UnitOfWork {
	return &unitOfWork{
		pool: pool,
		db:   pool,
	}
}

// Do executes fn within a database transaction.
//
// Flow:
//  1. BEGIN — starts a new transaction from the pool.
//  2. Creates a transaction-scoped UnitOfWork where Students() and Invoices()
//     return repositories bound to the same pgx.Tx.
//  3. Executes fn with the tx-scoped UnitOfWork.
//  4. If fn returns nil → COMMIT.
//  5. If fn returns error → ROLLBACK (via defer).
//  6. If fn panics → ROLLBACK (via defer), then re-panic.
//
// The deferred Rollback is a no-op if Commit already succeeded (pgx returns
// ErrTxClosed which we silently ignore).
func (u *unitOfWork) Do(ctx context.Context, fn func(tx domain.UnitOfWork) error) error {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// Rollback is safe after Commit — pgx returns ErrTxClosed (ignored).
	// Also runs on panic, ensuring the connection is released.
	defer tx.Rollback(ctx) //nolint:errcheck

	// Create a transaction-scoped UnitOfWork.
	// All repositories created from this instance share the same pgx.Tx.
	txUow := &unitOfWork{
		pool: u.pool,
		db:   tx,
	}

	if err := fn(txUow); err != nil {
		// Rollback happens in defer. Return the business error.
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// Students returns a StudentRepository using the current DBTX.
// In root mode, this is the pool (auto-commit).
// In transaction mode (inside Do), this is the pgx.Tx.
func (u *unitOfWork) Students() domain.StudentRepository {
	return NewStudentRepository(u.db)
}

// Invoices returns an InvoiceRepository using the current DBTX.
// Same DBTX scoping as Students().
func (u *unitOfWork) Invoices() domain.InvoiceRepository {
	return NewInvoiceRepository(u.db)
}

// ---------------------------------------------------------------------------
// Academic repositories
// ---------------------------------------------------------------------------

func (u *unitOfWork) Subjects() domain.SubjectRepository { return NewSubjectRepository(u.db) }
func (u *unitOfWork) Grades() domain.GradeRepository     { return NewGradeRepository(u.db) }

// ---------------------------------------------------------------------------
// Financial repositories
// ---------------------------------------------------------------------------

func (u *unitOfWork) Tuitions() domain.TuitionRepository   { return NewTuitionRepository(u.db) }
func (u *unitOfWork) Payments() domain.PaymentRepository   { return NewPaymentRepository(u.db) }
func (u *unitOfWork) Discounts() domain.DiscountRepository { return NewDiscountRepository(u.db) }

// ---------------------------------------------------------------------------
// Identity repositories
// ---------------------------------------------------------------------------

func (u *unitOfWork) Employees() domain.EmployeeRepository { return NewEmployeeRepository(u.db) }
func (u *unitOfWork) Users() domain.UserRepository         { return NewUserRepository(u.db) }


