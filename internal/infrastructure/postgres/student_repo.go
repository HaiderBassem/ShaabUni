package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// studentRepo implements domain.StudentRepository using PostgreSQL stored procedures.
// It holds a DBTX reference which is either a pool (auto-commit) or a transaction.
type studentRepo struct {
	db DBTX
}

// NewStudentRepository creates a StudentRepository backed by the given DBTX.
func NewStudentRepository(db DBTX) domain.StudentRepository {
	return &studentRepo{db: db}
}

// Create calls fn_create_student(...) and returns the new student's UUID.
func (r *studentRepo) Create(ctx context.Context, dto domain.CreateStudentDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_create_student($1, $2, $3, $4)",
		dto.DepartmentID, dto.BatchID, dto.FullName, dto.CurrentStage,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, mapError(err, "Student")
	}
	return id, nil
}

// GetByID calls fn_get_student_by_uuid(...) and scans the result into a Student.
func (r *studentRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Student, error) {
	var s domain.Student
	err := r.db.QueryRow(ctx,
		"SELECT * FROM fn_get_student_by_uuid($1)", id,
	).Scan(
		&s.ID,
		&s.DepartmentID, &s.DepartmentName,
		&s.BatchID, &s.BatchYear,
		&s.FullName, &s.CurrentStage, &s.Status,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, mapError(err, "Student")
	}
	return &s, nil
}

// List calls fn_list_students(...) with cursor-based pagination.
// It requests PageSize+1 rows to determine if there are more results,
// then trims the result set and sets NextCursor accordingly.
func (r *studentRepo) List(ctx context.Context, filter domain.StudentFilter) (*domain.PageResult[domain.Student], error) {
	filter.Normalize()

	// Fetch one extra row to detect "has more".
	limit := filter.PageSize + 1

	// Convert filter pointers for pgx (nil → SQL NULL).
	var cursor *uuid.UUID
	var deptID *uuid.UUID
	var batchID *uuid.UUID
	var status *string
	var nameSearch *string
	var stage *int

	if filter.Cursor != nil {
		cursor = filter.Cursor
	}
	if filter.DepartmentID != nil {
		deptID = filter.DepartmentID
	}
	if filter.BatchID != nil {
		batchID = filter.BatchID
	}
	if filter.Status != nil {
		status = filter.Status
	}
	if filter.NameSearch != nil && *filter.NameSearch != "" {
		nameSearch = filter.NameSearch
	}
	if filter.Stage != nil {
		stage = filter.Stage
	}

	rows, err := r.db.Query(ctx,
		"SELECT * FROM fn_list_students($1, $2, $3, $4, $5, $6, $7)",
		cursor, limit, deptID, batchID, status, nameSearch, stage,
	)
	if err != nil {
		return nil, mapError(err, "Student")
	}
	defer rows.Close()

	students := make([]domain.Student, 0, filter.PageSize)
	for rows.Next() {
		var s domain.Student
		if err := rows.Scan(
			&s.ID,
			&s.DepartmentID, &s.DepartmentName,
			&s.BatchID, &s.BatchYear,
			&s.FullName, &s.CurrentStage, &s.Status,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, mapError(err, "Student")
		}
		students = append(students, s)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err, "Student")
	}

	// Build the paginated result.
	result := &domain.PageResult[domain.Student]{
		HasMore: len(students) > filter.PageSize,
	}

	if result.HasMore {
		// Trim the extra row and set the cursor to the last visible item.
		result.Items = students[:filter.PageSize]
		lastID := result.Items[filter.PageSize-1].ID
		result.NextCursor = &lastID
	} else {
		result.Items = students
	}

	return result, nil
}

// Update calls fn_update_student(...) for a partial update.
// Nil pointer fields in the DTO are passed as SQL NULL (= "don't change").
func (r *studentRepo) Update(ctx context.Context, id uuid.UUID, dto domain.UpdateStudentDTO) error {
	if err := dto.Validate(); err != nil {
		return err
	}

	var ok bool
	err := r.db.QueryRow(ctx,
		"SELECT fn_update_student($1, $2, $3, $4, $5, $6)",
		id, dto.FullName, dto.CurrentStage, dto.Status,
		dto.DepartmentID, dto.BatchID,
	).Scan(&ok)

	if err != nil {
		return mapError(err, "Student")
	}
	return nil
}

// BulkPromote calls fn_bulk_promote_students to increment current_stage
// for the given list of student UUIDs. Returns the count of promoted students.
func (r *studentRepo) BulkPromote(ctx context.Context, studentIDs []uuid.UUID) (int, error) {
	if len(studentIDs) == 0 {
		return 0, nil
	}
	var count int
	err := r.db.QueryRow(ctx,
		"SELECT fn_bulk_promote_students($1)", studentIDs,
	).Scan(&count)
	if err != nil {
		return 0, mapError(err, "Student")
	}
	return count, nil
}
