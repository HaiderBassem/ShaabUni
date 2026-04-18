package domain

import (
	"time"

	"github.com/google/uuid"
)

// Employee represents a university staff member.
type Employee struct {
	ID             uuid.UUID `json:"id"`
	DepartmentID   uuid.UUID `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	FullName       string    `json:"full_name"`
	JobTitle       string    `json:"job_title"`
	HireDate       time.Time `json:"hire_date"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateEmployeeDTO struct {
	DepartmentID uuid.UUID `json:"department_id"`
	FullName     string    `json:"full_name"`
	JobTitle     string    `json:"job_title"`
}

func (d *CreateEmployeeDTO) Validate() error {
	if d.DepartmentID == uuid.Nil {
		return NewValidationError("Employee", "department_id", "required")
	}
	if len(d.FullName) < 2 {
		return NewValidationError("Employee", "full_name", "min 2 chars")
	}
	if len(d.JobTitle) < 2 {
		return NewValidationError("Employee", "job_title", "min 2 chars")
	}
	return nil
}

// User represents a login account linked to an employee or student.
type User struct {
	ID         uuid.UUID  `json:"id"`
	Username   string     `json:"username"`
	EmployeeID *uuid.UUID `json:"employee_id,omitempty"`
	StudentID  *uuid.UUID `json:"student_id,omitempty"`
	IsActive   bool       `json:"is_active"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type CreateUserDTO struct {
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"` // never expose
	EmployeeID   *uuid.UUID `json:"employee_id,omitempty"`
	StudentID    *uuid.UUID `json:"student_id,omitempty"`
}

func (d *CreateUserDTO) Validate() error {
	if len(d.Username) < 3 {
		return NewValidationError("User", "username", "min 3 chars")
	}
	if len(d.PasswordHash) == 0 {
		return NewValidationError("User", "password_hash", "required")
	}
	empSet := d.EmployeeID != nil && *d.EmployeeID != uuid.Nil
	stuSet := d.StudentID != nil && *d.StudentID != uuid.Nil
	if empSet == stuSet { // both set or neither set
		return NewValidationError("User", "identity", "exactly one of employee_id or student_id required")
	}
	return nil
}

// HireEmployeeDTO combines employee creation + user account + role assignment.
type HireEmployeeDTO struct {
	Employee     CreateEmployeeDTO `json:"employee"`
	Username     string            `json:"username"`
	PasswordHash string            `json:"-"`
	RoleID       uuid.UUID         `json:"role_id"`
}

func (d *HireEmployeeDTO) Validate() error {
	if err := d.Employee.Validate(); err != nil {
		return err
	}
	if len(d.Username) < 3 {
		return NewValidationError("HireEmployee", "username", "min 3 chars")
	}
	if len(d.PasswordHash) == 0 {
		return NewValidationError("HireEmployee", "password_hash", "required")
	}
	if d.RoleID == uuid.Nil {
		return NewValidationError("HireEmployee", "role_id", "required")
	}
	return nil
}

// UserWithRoles is the login-specific projection of a user account.
// It includes the password hash (for bcrypt comparison in the service layer)
// and the list of assigned role names (for JWT claims).
//
// This type is intentionally separate from User to prevent accidental
// exposure of the password hash in API responses.
type UserWithRoles struct {
	ID           uuid.UUID  `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"` // never serialize
	EmployeeID   *uuid.UUID `json:"employee_id,omitempty"`
	StudentID    *uuid.UUID `json:"student_id,omitempty"`
	IsActive     bool       `json:"is_active"`
	Roles        []string   `json:"roles"`
}
