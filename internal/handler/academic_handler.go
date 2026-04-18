package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/haiderbassem/shaabuni/internal/domain"
	"github.com/haiderbassem/shaabuni/internal/service"
)

// AcademicHandler handles HTTP requests for subjects, grades, and promotions.
type AcademicHandler struct {
	svc *service.AcademicService
}

// NewAcademicHandler creates an AcademicHandler with the given service.
func NewAcademicHandler(svc *service.AcademicService) *AcademicHandler {
	return &AcademicHandler{svc: svc}
}

// =============================================================================
// GET /api/v1/subjects
// =============================================================================

// ListSubjects handles GET /api/v1/subjects
//
// Query: ?department_id=<uuid>&stage=<int> (both required)
func (h *AcademicHandler) ListSubjects(w http.ResponseWriter, r *http.Request) {
	deptStr := r.URL.Query().Get("department_id")
	if deptStr == "" {
		respondError(w, domain.NewValidationError("Query", "department_id", "required"))
		return
	}
	deptID, err := uuid.Parse(deptStr)
	if err != nil {
		respondError(w, domain.NewValidationError("Query", "department_id", "invalid UUID"))
		return
	}

	stageStr := r.URL.Query().Get("stage")
	if stageStr == "" {
		respondError(w, domain.NewValidationError("Query", "stage", "required"))
		return
	}
	stage, convErr := strconv.Atoi(stageStr)
	if convErr != nil || stage <= 0 {
		respondError(w, domain.NewValidationError("Query", "stage", "must be a positive integer"))
		return
	}

	subjects, err := h.svc.ListSubjectsByDepartment(r.Context(), deptID, stage)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, subjects)
}

// =============================================================================
// POST /api/v1/subjects
// =============================================================================

type createSubjectRequest struct {
	DepartmentID uuid.UUID `json:"department_id"`
	BatchID      uuid.UUID `json:"batch_id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	StageNumber  int       `json:"stage_number"`
	Semester     int       `json:"semester"`
	Units        int       `json:"units"`
}

// CreateSubject handles POST /api/v1/subjects
//
// Request body:
//
//	{
//	  "department_id": "uuid",
//	  "batch_id":      "uuid",
//	  "name":          "Mathematics I",
//	  "code":          "MATH101",
//	  "stage_number":  1,
//	  "semester":      1,
//	  "units":         3
//	}
//
// Success: 201 Created with subject_id.
func (h *AcademicHandler) CreateSubject(w http.ResponseWriter, r *http.Request) {
	var req createSubjectRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	dto := domain.CreateSubjectDTO{
		DepartmentID: req.DepartmentID,
		BatchID:      req.BatchID,
		Name:         req.Name,
		Code:         req.Code,
		StageNumber:  req.StageNumber,
		Semester:     req.Semester,
		Units:        req.Units,
	}

	subjectID, err := h.svc.CreateSubject(r.Context(), dto)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]any{
		"subject_id": subjectID,
		"message":    "subject created successfully",
	})
}

// =============================================================================
// POST /api/v1/grades
// =============================================================================

type submitGradeRequest struct {
	StudentID    uuid.UUID `json:"student_id"`
	SubjectID    uuid.UUID `json:"subject_id"`
	MidtermScore string    `json:"midterm_score"` // string for decimal precision
	FinalScore   string    `json:"final_score"`   // string for decimal precision
	AcademicYear string    `json:"academic_year"`
}

// SubmitGrade handles POST /api/v1/grades
//
// Request body:
//
//	{
//	  "student_id":    "uuid",
//	  "subject_id":    "uuid",
//	  "midterm_score": "35.50",
//	  "final_score":   "52.00",
//	  "academic_year": "2025-2026"
//	}
//
// Success: 201 Created with grade_id.
// Note: total_score and is_passed are auto-calculated by the database.
func (h *AcademicHandler) SubmitGrade(w http.ResponseWriter, r *http.Request) {
	var req submitGradeRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	midterm, err := decimal.NewFromString(req.MidtermScore)
	if err != nil {
		respondError(w, domain.NewValidationError(
			"Grade", "midterm_score", "invalid decimal format: "+req.MidtermScore,
		))
		return
	}

	final, err := decimal.NewFromString(req.FinalScore)
	if err != nil {
		respondError(w, domain.NewValidationError(
			"Grade", "final_score", "invalid decimal format: "+req.FinalScore,
		))
		return
	}

	dto := domain.SubmitGradeDTO{
		StudentID:    req.StudentID,
		SubjectID:    req.SubjectID,
		MidtermScore: midterm,
		FinalScore:   final,
		AcademicYear: req.AcademicYear,
	}

	gradeID, err := h.svc.SubmitGrades(r.Context(), dto)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]any{
		"grade_id": gradeID,
		"message":  "grade submitted successfully",
	})
}

// =============================================================================
// POST /api/v1/promote
// =============================================================================

type promoteRequest struct {
	DepartmentID uuid.UUID `json:"department_id"`
	BatchID      uuid.UUID `json:"batch_id"`
	AcademicYear string    `json:"academic_year"`
}

// PromoteStudents handles POST /api/v1/promote
//
// Request body:
//
//	{
//	  "department_id": "uuid",
//	  "batch_id":      "uuid",
//	  "academic_year": "2025-2026"
//	}
//
// Success: 200 OK with count of promoted students.
func (h *AcademicHandler) PromoteStudents(w http.ResponseWriter, r *http.Request) {
	var req promoteRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	filter := domain.PromoteFilter{
		DepartmentID: req.DepartmentID,
		BatchID:      req.BatchID,
		AcademicYear: req.AcademicYear,
	}

	count, err := h.svc.PromoteStudents(r.Context(), filter)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"promoted_count": count,
		"message":        "student promotion completed",
	})
}
