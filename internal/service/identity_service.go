package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// IdentityService handles employee onboarding, RBAC account setup,
// and user authentication (login).
type IdentityService struct {
	uow       domain.UnitOfWork
	jwtSecret []byte        // HMAC-SHA256 signing key
	jwtTTL    time.Duration // Token time-to-live
}

// NewIdentityService creates an IdentityService.
//
// Parameters:
//   - uow: the UnitOfWork for database operations.
//   - jwtSecret: the HMAC-SHA256 secret for signing JWTs.
//     Must be at least 32 bytes in production.
//   - jwtTTL: how long tokens remain valid (e.g., 24 * time.Hour).
func NewIdentityService(uow domain.UnitOfWork, jwtSecret string, jwtTTL time.Duration) *IdentityService {
	return &IdentityService{
		uow:       uow,
		jwtSecret: []byte(jwtSecret),
		jwtTTL:    jwtTTL,
	}
}

// =============================================================================
// Authentication (Login)
// =============================================================================

// ShaabUniClaims are the custom JWT claims embedded in every token.
// They include the standard RegisteredClaims (exp, iat, sub) plus
// application-specific fields for RBAC and identity linking.
type ShaabUniClaims struct {
	jwt.RegisteredClaims

	// Roles contains the user's RBAC role names (e.g., ["super_admin", "professor"]).
	Roles []string `json:"roles"`

	// EmployeeID is set if the user is linked to an employee record.
	EmployeeID *uuid.UUID `json:"employee_id,omitempty"`

	// StudentID is set if the user is linked to a student record.
	StudentID *uuid.UUID `json:"student_id,omitempty"`
}

// AuthResult is the response from a successful authentication.
type AuthResult struct {
	Token      string     `json:"token"`
	UserID     uuid.UUID  `json:"user_id"`
	Username   string     `json:"username"`
	Roles      []string   `json:"roles"`
	EmployeeID *uuid.UUID `json:"employee_id,omitempty"`
	StudentID  *uuid.UUID `json:"student_id,omitempty"`
	ExpiresAt  time.Time  `json:"expires_at"`
}

// AuthenticateUser validates credentials and generates a JWT token.
//
// Flow:
//  1. Fetch the user by username (including password hash and roles).
//  2. Verify the account is active.
//  3. Compare the plaintext password with the stored bcrypt hash.
//  4. Generate a signed JWT with user_id, roles, and linked entity IDs.
//
// Returns ErrUnauthorized for invalid credentials or inactive accounts.
// Returns ErrNotFound (via repository) if the username doesn't exist.
func (s *IdentityService) AuthenticateUser(
	ctx context.Context,
	username, plainPassword string,
) (*AuthResult, error) {

	// Input validation.
	if username == "" {
		return nil, domain.NewValidationError("Auth", "username", "required")
	}
	if plainPassword == "" {
		return nil, domain.NewValidationError("Auth", "password", "required")
	}

	// Step 1: Fetch user with password hash and roles.
	user, err := s.uow.Users().GetByUsername(ctx, username)
	if err != nil {
		// Map "not found" to a generic auth error to avoid username enumeration.
		if errors.Is(err, domain.ErrNotFound) {
			return nil, &domain.DomainError{
				Err:     domain.ErrUnauthorized,
				Entity:  "Auth",
				Message: "invalid username or password",
			}
		}
		return nil, fmt.Errorf("get user: %w", err)
	}

	// Step 2: Check account is active.
	if !user.IsActive {
		return nil, &domain.DomainError{
			Err:     domain.ErrUnauthorized,
			Entity:  "Auth",
			Message: "account is deactivated",
		}
	}

	// Step 3: Compare password with bcrypt hash.
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(plainPassword)); err != nil {
		return nil, &domain.DomainError{
			Err:     domain.ErrUnauthorized,
			Entity:  "Auth",
			Message: "invalid username or password",
		}
	}

	// Step 4: Generate JWT.
	now := time.Now()
	expiresAt := now.Add(s.jwtTTL)

	claims := ShaabUniClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			Issuer:    "shaabuni",
		},
		Roles:      user.Roles,
		EmployeeID: user.EmployeeID,
		StudentID:  user.StudentID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}

	return &AuthResult{
		Token:      signed,
		UserID:     user.ID,
		Username:   user.Username,
		Roles:      user.Roles,
		EmployeeID: user.EmployeeID,
		StudentID:  user.StudentID,
		ExpiresAt:  expiresAt,
	}, nil
}

// HashPassword generates a bcrypt hash from a plaintext password.
// Exported so the handler layer can hash before passing to HireEmployee.
func HashPassword(plainPassword string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// =============================================================================
// Employee Onboarding
// =============================================================================

// HireEmployeeResult contains the IDs generated by the hire flow.
type HireEmployeeResult struct {
	EmployeeID uuid.UUID `json:"employee_id"`
	UserID     uuid.UUID `json:"user_id"`
}

// HireEmployee creates an employee record, generates their login account,
// and assigns their RBAC role — all in a single atomic transaction.
//
// IMPORTANT: dto.PasswordHash must already be bcrypt-hashed by the caller
// (the handler layer). The service layer does NOT hash passwords — it stores
// whatever hash it receives.
//
// Transaction flow:
//  1. Create the employee record (linked to department).
//  2. Create the user account (linked to employee, with hashed password).
//  3. Assign the specified role to the user.
//
// If ANY step fails, everything is rolled back.
func (s *IdentityService) HireEmployee(
	ctx context.Context,
	dto domain.HireEmployeeDTO,
) (*HireEmployeeResult, error) {

	if err := dto.Validate(); err != nil {
		return nil, fmt.Errorf("validate hire: %w", err)
	}

	var result HireEmployeeResult

	err := s.uow.Do(ctx, func(tx domain.UnitOfWork) error {
		// Step 1: Create the employee.
		empID, err := tx.Employees().Create(ctx, dto.Employee)
		if err != nil {
			return fmt.Errorf("create employee: %w", err)
		}
		result.EmployeeID = empID

		// Step 2: Create their user account.
		userDTO := domain.CreateUserDTO{
			Username:     dto.Username,
			PasswordHash: dto.PasswordHash,
			EmployeeID:   &empID,
		}
		userID, err := tx.Users().Create(ctx, userDTO)
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		result.UserID = userID

		// Step 3: Assign the RBAC role.
		if err := tx.Users().AssignRole(ctx, userID, dto.RoleID); err != nil {
			return fmt.Errorf("assign role: %w", err)
		}

		return nil // → COMMIT
	})

	if err != nil {
		return nil, err
	}
	return &result, nil
}
