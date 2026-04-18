package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/haiderbassem/shaabuni/internal/domain"
	"github.com/haiderbassem/shaabuni/internal/service"
)

// StudentHandler handles HTTP requests for student CRUD and dashboard.
type StudentHandler struct {
	svc *service.EnrollmentService
}

// NewStudentHandler creates a StudentHandler with the given service.
func NewStudentHandler(svc *service.EnrollmentService) *StudentHandler {
	return &StudentHandler{svc: svc}
}

// =============================================================================
// GET /api/v1/students/{id}
// =============================================================================

// Get handles GET /api/v1/students/{id}
// Returns a student's full profile with department and batch info.
func (h *StudentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		respondError(w, err)
		return
	}

	student, err := h.svc.GetStudentProfile(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, student)
}

// =============================================================================
// GET /api/v1/students
// =============================================================================

// List handles GET /api/v1/students
//
// Query parameters:
//
//	?cursor=<uuid>          — cursor for pagination (last seen ID)
//	&page_size=20           — results per page (1-100, default 20)
//	&department_id=<uuid>   — filter by department
//	&batch_id=<uuid>        — filter by batch
//	&status=active          — filter by status
func (h *StudentHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.StudentFilter{}

	// Parse optional cursor.
	if cursorStr := r.URL.Query().Get("cursor"); cursorStr != "" {
		cursor, err := uuid.Parse(cursorStr)
		if err != nil {
			respondError(w, domain.NewValidationError("Query", "cursor", "invalid UUID"))
			return
		}
		filter.Cursor = &cursor
	}

	// Parse optional page_size (Normalize handles defaults and clamping).
	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		var pageSize int
		if _, err := parseIntParam(pageSizeStr, &pageSize); err != nil {
			respondError(w, domain.NewValidationError("Query", "page_size", "must be a number"))
			return
		}
		filter.PageSize = pageSize
	}

	// Parse optional department filter.
	if deptStr := r.URL.Query().Get("department_id"); deptStr != "" {
		deptID, err := uuid.Parse(deptStr)
		if err != nil {
			respondError(w, domain.NewValidationError("Query", "department_id", "invalid UUID"))
			return
		}
		filter.DepartmentID = &deptID
	}

	// Parse optional batch filter.
	if batchStr := r.URL.Query().Get("batch_id"); batchStr != "" {
		batchID, err := uuid.Parse(batchStr)
		if err != nil {
			respondError(w, domain.NewValidationError("Query", "batch_id", "invalid UUID"))
			return
		}
		filter.BatchID = &batchID
	}

	// Parse optional status filter.
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = &status
	}

	// Optional partial name search (server-side ILIKE).
	if q := strings.TrimSpace(r.URL.Query().Get("name_search")); q != "" {
		filter.NameSearch = &q
	}

	// Optional academic stage (current_stage).
	if stageStr := r.URL.Query().Get("stage"); stageStr != "" {
		stage, convErr := strconv.Atoi(stageStr)
		if convErr != nil || stage <= 0 {
			respondError(w, domain.NewValidationError("Query", "stage", "must be a positive integer"))
			return
		}
		filter.Stage = &stage
	}

	result, err := h.svc.ListStudents(r.Context(), filter)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// =============================================================================
// PATCH /api/v1/students/{id}
// =============================================================================

// Update handles PATCH /api/v1/students/{id}
// Performs a partial update — only provided fields are changed.
func (h *StudentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		respondError(w, err)
		return
	}

	var dto domain.UpdateStudentDTO
	if err := decodeJSON(r, &dto); err != nil {
		respondError(w, err)
		return
	}

	if err := h.svc.UpdateStudent(r.Context(), id, dto); err != nil {
		respondError(w, err)
		return
	}

	respondMessage(w, http.StatusOK, "student updated successfully")
}

// =============================================================================
// GET /api/v1/students/{id}/dashboard
// =============================================================================

// Dashboard handles GET /api/v1/students/{id}/dashboard
// Returns the student profile, active invoice, subjects, and grades.
func (h *StudentHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		respondError(w, err)
		return
	}

	dashboard, err := h.svc.GetStudentDashboard(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, dashboard)
}

// =============================================================================
// Helpers
// =============================================================================

// parseUUIDParam extracts and validates a UUID path parameter.
func parseUUIDParam(r *http.Request, param string) (uuid.UUID, error) {
	raw := chi.URLParam(r, param)
	if raw == "" {
		return uuid.Nil, domain.NewValidationError("URL", param, param+" is required")
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domain.NewValidationError("URL", param, "invalid UUID format")
	}

	return id, nil
}

// parseIntParam converts a string to an int.
func parseIntParam(s string, dst *int) (bool, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return false, domain.NewValidationError("Query", "", "not a number")
		}
		n = n*10 + int(c-'0')
	}
	*dst = n
	return true, nil
}
