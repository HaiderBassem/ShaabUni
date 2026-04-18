package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// =============================================================================
// EmployeeRepository
// =============================================================================

type employeeRepo struct{ db DBTX }

func NewEmployeeRepository(db DBTX) domain.EmployeeRepository {
	return &employeeRepo{db: db}
}

func (r *employeeRepo) Create(ctx context.Context, dto domain.CreateEmployeeDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_create_employee($1,$2,$3)",
		dto.DepartmentID, dto.FullName, dto.JobTitle,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, mapError(err, "Employee")
	}
	return id, nil
}

func (r *employeeRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Employee, error) {
	var e domain.Employee
	var hireDate time.Time
	err := r.db.QueryRow(ctx, "SELECT * FROM fn_get_employee_by_uuid($1)", id).Scan(
		&e.ID, &e.DepartmentID, &e.DepartmentName,
		&e.FullName, &e.JobTitle, &hireDate,
		&e.Status, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, mapError(err, "Employee")
	}
	e.HireDate = hireDate
	return &e, nil
}

// =============================================================================
// UserRepository
// =============================================================================

type userRepo struct{ db DBTX }

func NewUserRepository(db DBTX) domain.UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, dto domain.CreateUserDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}
	// Convert pointer UUIDs for pgx (nil → SQL NULL).
	var empUUID *uuid.UUID
	var stuUUID *uuid.UUID
	if dto.EmployeeID != nil && *dto.EmployeeID != uuid.Nil {
		empUUID = dto.EmployeeID
	}
	if dto.StudentID != nil && *dto.StudentID != uuid.Nil {
		stuUUID = dto.StudentID
	}

	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_create_user($1,$2,$3,$4)",
		dto.Username, dto.PasswordHash, empUUID, stuUUID,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, mapError(err, "User")
	}
	return id, nil
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var u domain.User
	err := r.db.QueryRow(ctx, "SELECT * FROM fn_get_user_by_uuid($1)", id).Scan(
		&u.ID, &u.Username,
		&u.EmployeeID, &u.StudentID,
		&u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, mapError(err, "User")
	}
	return &u, nil
}

func (r *userRepo) AssignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		"SELECT fn_assign_role_to_user($1,$2)", userID, roleID,
	)
	if err != nil {
		return mapError(err, "UserRole")
	}
	return nil
}

// GetByUsername fetches a user by username including the password hash and
// aggregated role names. This is the backbone of the login/auth flow.
//
// NOTE: this query intentionally reads directly from tables instead of relying
// on a stored procedure so login keeps working even if DB migrations are
// partially applied.
func (r *userRepo) GetByUsername(ctx context.Context, username string) (*domain.UserWithRoles, error) {
	var u domain.UserWithRoles

	err := r.db.QueryRow(ctx,
		`SELECT
			u.public_id,
			u.username,
			u.password_hash,
			e.public_id AS employee_id,
			s.public_id AS student_id,
			u.is_active,
			COALESCE(
				ARRAY_AGG(r.name) FILTER (WHERE r.name IS NOT NULL),
				'{}'::TEXT[]
			) AS roles
		FROM users u
		LEFT JOIN employees e ON e.id = u.employee_id
		LEFT JOIN students s ON s.id = u.student_id
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles r ON r.id = ur.role_id
		WHERE u.username = $1
		GROUP BY u.public_id, u.username, u.password_hash, e.public_id, s.public_id, u.is_active`,
		username,
	).Scan(
		&u.ID, &u.Username, &u.PasswordHash,
		&u.EmployeeID, &u.StudentID,
		&u.IsActive, &u.Roles,
	)
	if err != nil {
		return nil, mapError(err, "User")
	}
	return &u, nil
}
