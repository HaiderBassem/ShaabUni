package handler

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/haiderbassem/shaabuni/internal/domain"
	"github.com/haiderbassem/shaabuni/internal/service"
)

// IdentityHandler handles HTTP requests for authentication,
// employee onboarding, and user management.
type IdentityHandler struct {
	svc *service.IdentityService
}

// NewIdentityHandler creates an IdentityHandler with the given service.
func NewIdentityHandler(svc *service.IdentityService) *IdentityHandler {
	return &IdentityHandler{svc: svc}
}

// =============================================================================
// POST /api/v1/login (PUBLIC — no auth required)
// =============================================================================

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login handles POST /api/v1/login
//
// Authenticates a user by username and password, returning a signed JWT
// token that must be included in subsequent requests as:
//
//	Authorization: Bearer <token>
//
// Request body:
//
//	{
//	  "username": "ahmed.hassan",
//	  "password": "secureP@ss123"
//	}
//
// Success: 200 OK with token, user info, and expiry.
//
//	{
//	  "success": true,
//	  "data": {
//	    "token": "eyJhbGciOiJIUzI1NiIs...",
//	    "user_id": "uuid",
//	    "username": "ahmed.hassan",
//	    "roles": ["super_admin"],
//	    "expires_at": "2025-04-19T02:06:00Z"
//	  }
//	}
//
// Errors: 400 (missing fields), 401 (bad credentials / inactive account).
func (h *IdentityHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	result, err := h.svc.AuthenticateUser(r.Context(), req.Username, req.Password)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// =============================================================================
// POST /api/v1/employees/hire (PROTECTED — super_admin only)
// =============================================================================

type hireEmployeeRequest struct {
	DepartmentID uuid.UUID `json:"department_id"`
	FullName     string    `json:"full_name"`
	JobTitle     string    `json:"job_title"`
	Username     string    `json:"username"`
	Password     string    `json:"password"` // plaintext — hashed here before service
	RoleID       uuid.UUID `json:"role_id"`
}

// HireEmployee handles POST /api/v1/employees/hire
//
// This endpoint atomically creates an employee, their login account,
// and assigns an RBAC role — all in a single database transaction.
//
// The password is hashed with bcrypt HERE in the handler before reaching
// the service layer. The service layer never sees plaintext passwords.
//
// Request body:
//
//	{
//	  "department_id": "uuid",
//	  "full_name":     "Dr. Ahmed Hassan",
//	  "job_title":     "Professor",
//	  "username":      "ahmed.hassan",
//	  "password":      "secureP@ss123",
//	  "role_id":       "uuid"
//	}
//
// Success: 201 Created with employee_id and user_id.
func (h *IdentityHandler) HireEmployee(w http.ResponseWriter, r *http.Request) {
	var req hireEmployeeRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	// Validate password strength.
	if len(req.Password) < 6 {
		respondError(w, domain.NewValidationError(
			"HireEmployee", "password", "must be at least 6 characters",
		))
		return
	}

	// Hash password with bcrypt BEFORE passing to service layer.
	passwordHash, err := service.HashPassword(req.Password)
	if err != nil {
		respondError(w, domain.NewValidationError(
			"HireEmployee", "password", "failed to hash password",
		))
		return
	}

	dto := domain.HireEmployeeDTO{
		Employee: domain.CreateEmployeeDTO{
			DepartmentID: req.DepartmentID,
			FullName:     req.FullName,
			JobTitle:     req.JobTitle,
		},
		Username:     req.Username,
		PasswordHash: passwordHash,
		RoleID:       req.RoleID,
	}

	result, err := h.svc.HireEmployee(r.Context(), dto)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]any{
		"employee_id": result.EmployeeID,
		"user_id":     result.UserID,
		"message":     "employee hired and account created successfully",
	})
}
