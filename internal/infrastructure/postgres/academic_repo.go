package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// =============================================================================
// SubjectRepository
// =============================================================================

type subjectRepo struct{ db DBTX }

func NewSubjectRepository(db DBTX) domain.SubjectRepository {
	return &subjectRepo{db: db}
}

func (r *subjectRepo) Create(ctx context.Context, dto domain.CreateSubjectDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_create_subject($1,$2,$3,$4,$5,$6,$7)",
		dto.DepartmentID, dto.BatchID, dto.Name, dto.Code,
		dto.StageNumber, dto.Semester, dto.Units,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, mapError(err, "Subject")
	}
	return id, nil
}

func (r *subjectRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subject, error) {
	var s domain.Subject
	err := r.db.QueryRow(ctx, "SELECT * FROM fn_get_subject_by_uuid($1)", id).Scan(
		&s.ID, &s.DepartmentID, &s.DepartmentName,
		&s.BatchID, &s.BatchYear,
		&s.Name, &s.Code, &s.StageNumber, &s.Semester, &s.Units,
	)
	if err != nil {
		return nil, mapError(err, "Subject")
	}
	return &s, nil
}

func (r *subjectRepo) ListByDepartment(ctx context.Context, deptID uuid.UUID, stage int) ([]domain.Subject, error) {
	rows, err := r.db.Query(ctx, "SELECT * FROM fn_list_subjects_by_dept($1,$2)", deptID, stage)
	if err != nil {
		return nil, mapError(err, "Subject")
	}
	defer rows.Close()

	var subjects []domain.Subject
	for rows.Next() {
		var s domain.Subject
		if err := rows.Scan(
			&s.ID, &s.DepartmentID, &s.DepartmentName,
			&s.BatchID, &s.BatchYear,
			&s.Name, &s.Code, &s.StageNumber, &s.Semester, &s.Units,
		); err != nil {
			return nil, mapError(err, "Subject")
		}
		subjects = append(subjects, s)
	}
	return subjects, rows.Err()
}

// =============================================================================
// GradeRepository
// =============================================================================

type gradeRepo struct{ db DBTX }

func NewGradeRepository(db DBTX) domain.GradeRepository {
	return &gradeRepo{db: db}
}

func (r *gradeRepo) Submit(ctx context.Context, dto domain.SubmitGradeDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := r.db.QueryRow(ctx,
		"SELECT fn_record_grade($1,$2,$3,$4,$5)",
		dto.StudentID, dto.SubjectID,
		decimalToNumeric(dto.MidtermScore), decimalToNumeric(dto.FinalScore),
		dto.AcademicYear,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, mapError(err, "Grade")
	}
	return id, nil
}

func (r *gradeRepo) GetByStudent(ctx context.Context, studentID uuid.UUID, year string) ([]domain.Grade, error) {
	rows, err := r.db.Query(ctx, "SELECT * FROM fn_get_grades_by_student($1,$2)", studentID, year)
	if err != nil {
		return nil, mapError(err, "Grade")
	}
	defer rows.Close()

	var grades []domain.Grade
	for rows.Next() {
		var g domain.Grade
		var midNum, finNum, totNum pgtype.Numeric
		if err := rows.Scan(
			&g.ID, &g.StudentID, &g.StudentName,
			&g.SubjectID, &g.SubjectName,
			&midNum, &finNum, &totNum,
			&g.IsPassed, &g.AcademicYear,
		); err != nil {
			return nil, mapError(err, "Grade")
		}
		g.MidtermScore = numericToDecimal(midNum)
		g.FinalScore = numericToDecimal(finNum)
		g.TotalScore = numericToDecimal(totNum)
		grades = append(grades, g)
	}
	return grades, rows.Err()
}

func (r *gradeRepo) ListPassedStudentIDs(ctx context.Context, deptID, batchID uuid.UUID, stage int, year string) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx,
		"SELECT * FROM fn_list_passed_student_ids($1,$2,$3,$4)",
		deptID, batchID, stage, year,
	)
	if err != nil {
		return nil, mapError(err, "Grade")
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, mapError(err, "Grade")
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
