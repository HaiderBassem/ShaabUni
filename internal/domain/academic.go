package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Subject represents a course/module offered in a department.
type Subject struct {
	ID             uuid.UUID `json:"id"`
	DepartmentID   uuid.UUID `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	BatchID        uuid.UUID `json:"batch_id"`
	BatchYear      int       `json:"batch_year"`
	Name           string    `json:"name"`
	Code           string    `json:"code"`
	StageNumber    int       `json:"stage_number"`
	Semester       int       `json:"semester"`
	Units          int       `json:"units"`
}

type CreateSubjectDTO struct {
	DepartmentID uuid.UUID `json:"department_id"`
	BatchID      uuid.UUID `json:"batch_id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	StageNumber  int       `json:"stage_number"`
	Semester     int       `json:"semester"`
	Units        int       `json:"units"`
}

func (d *CreateSubjectDTO) Validate() error {
	if d.DepartmentID == uuid.Nil {
		return NewValidationError("Subject", "department_id", "required")
	}
	if d.BatchID == uuid.Nil {
		return NewValidationError("Subject", "batch_id", "required")
	}
	if len(d.Name) < 2 {
		return NewValidationError("Subject", "name", "min 2 chars")
	}
	if d.StageNumber <= 0 {
		return NewValidationError("Subject", "stage_number", "must be positive")
	}
	if d.Semester != 1 && d.Semester != 2 {
		return NewValidationError("Subject", "semester", "must be 1 or 2")
	}
	if d.Units <= 0 {
		return NewValidationError("Subject", "units", "must be positive")
	}
	return nil
}

// Grade represents a student's score in a subject.
type Grade struct {
	ID           uuid.UUID       `json:"id"`
	StudentID    uuid.UUID       `json:"student_id"`
	StudentName  string          `json:"student_name"`
	SubjectID    uuid.UUID       `json:"subject_id"`
	SubjectName  string          `json:"subject_name"`
	MidtermScore decimal.Decimal `json:"midterm_score"`
	FinalScore   decimal.Decimal `json:"final_score"`
	TotalScore   decimal.Decimal `json:"total_score"`
	IsPassed     bool            `json:"is_passed"`
	AcademicYear string          `json:"academic_year"`
}

type SubmitGradeDTO struct {
	StudentID    uuid.UUID       `json:"student_id"`
	SubjectID    uuid.UUID       `json:"subject_id"`
	MidtermScore decimal.Decimal `json:"midterm_score"`
	FinalScore   decimal.Decimal `json:"final_score"`
	AcademicYear string          `json:"academic_year"`
}

func (d *SubmitGradeDTO) Validate() error {
	if d.StudentID == uuid.Nil {
		return NewValidationError("Grade", "student_id", "required")
	}
	if d.SubjectID == uuid.Nil {
		return NewValidationError("Grade", "subject_id", "required")
	}
	if d.MidtermScore.LessThan(decimal.Zero) || d.MidtermScore.GreaterThan(decimal.NewFromInt(40)) {
		return NewValidationError("Grade", "midterm_score", "must be 0-40")
	}
	if d.FinalScore.LessThan(decimal.Zero) || d.FinalScore.GreaterThan(decimal.NewFromInt(60)) {
		return NewValidationError("Grade", "final_score", "must be 0-60")
	}
	if d.AcademicYear == "" {
		return NewValidationError("Grade", "academic_year", "required")
	}
	return nil
}

// PromoteFilter identifies which students to evaluate for promotion.
type PromoteFilter struct {
	DepartmentID uuid.UUID `json:"department_id"`
	BatchID      uuid.UUID `json:"batch_id"`
	AcademicYear string    `json:"academic_year"`
}
