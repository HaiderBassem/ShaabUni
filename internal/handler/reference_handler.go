package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// ReferenceHandler exposes small read-only lookup endpoints backed by the pool.
type ReferenceHandler struct {
	pool *pgxpool.Pool
}

// NewReferenceHandler creates a ReferenceHandler.
func NewReferenceHandler(pool *pgxpool.Pool) *ReferenceHandler {
	return &ReferenceHandler{pool: pool}
}

type departmentRow struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	TotalStages int       `json:"total_stages"`
}

// ListDepartments handles GET /api/v1/departments
func (h *ReferenceHandler) ListDepartments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(),
		`SELECT public_id, name, total_stages FROM departments ORDER BY name ASC`,
	)
	if err != nil {
		respondError(w, err)
		return
	}
	defer rows.Close()

	var out []departmentRow
	for rows.Next() {
		var row departmentRow
		if err := rows.Scan(&row.ID, &row.Name, &row.TotalStages); err != nil {
			respondError(w, err)
			return
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, out)
}

type batchRow struct {
	ID   uuid.UUID `json:"id"`
	Year int       `json:"year"`
}

// ListBatches handles GET /api/v1/batches
func (h *ReferenceHandler) ListBatches(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(),
		`SELECT public_id, enrollment_year FROM batches ORDER BY enrollment_year DESC`,
	)
	if err != nil {
		respondError(w, err)
		return
	}
	defer rows.Close()

	var out []batchRow
	for rows.Next() {
		var row batchRow
		if err := rows.Scan(&row.ID, &row.Year); err != nil {
			respondError(w, err)
			return
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, out)
}

type discountAPI struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	DiscountType string    `json:"discount_type"`
	Value        string    `json:"value"`
}

// ListDiscounts handles GET /api/v1/discounts
func (h *ReferenceHandler) ListDiscounts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(),
		`SELECT public_id, name, discount_type, value::text FROM discounts ORDER BY name ASC`,
	)
	if err != nil {
		respondError(w, err)
		return
	}
	defer rows.Close()

	var out []discountAPI
	for rows.Next() {
		var row discountAPI
		if err := rows.Scan(&row.ID, &row.Name, &row.DiscountType, &row.Value); err != nil {
			respondError(w, err)
			return
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, out)
}

// TuitionPreview handles GET /api/v1/tuitions/preview
// Query: department_id, stage, academic_year — returns configured base tuition amount as decimal string.
func (h *ReferenceHandler) TuitionPreview(w http.ResponseWriter, r *http.Request) {
	deptStr := r.URL.Query().Get("department_id")
	year := r.URL.Query().Get("academic_year")
	stageStr := r.URL.Query().Get("stage")
	if deptStr == "" || year == "" || stageStr == "" {
		respondError(w, domain.NewValidationError("Query", "", "department_id, stage, and academic_year are required"))
		return
	}
	deptID, err := uuid.Parse(deptStr)
	if err != nil {
		respondError(w, domain.NewValidationError("Query", "department_id", "invalid UUID"))
		return
	}
	var stage int
	if _, err := parseIntParam(stageStr, &stage); err != nil || stage <= 0 {
		respondError(w, domain.NewValidationError("Query", "stage", "must be a positive integer"))
		return
	}

	var amount string
	err = h.pool.QueryRow(r.Context(),
		`SELECT fn_get_tuition_amount($1, $2, $3)::text`,
		deptID, stage, year,
	).Scan(&amount)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"base_amount": amount,
	})
}
