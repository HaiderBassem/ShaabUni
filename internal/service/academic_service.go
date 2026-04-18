package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/haiderbassem/shaabuni/internal/domain"
)

// AcademicService handles curriculum and grading operations.
type AcademicService struct {
	uow domain.UnitOfWork
}

func NewAcademicService(uow domain.UnitOfWork) *AcademicService {
	return &AcademicService{uow: uow}
}

// CreateSubject creates a new subject linked to a department and batch.
// Single-table write — no transaction needed.
func (s *AcademicService) CreateSubject(ctx context.Context, dto domain.CreateSubjectDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, fmt.Errorf("validate subject: %w", err)
	}
	return s.uow.Subjects().Create(ctx, dto)
}

// SubmitGrades records a student's scores for a subject.
// Validates midterm (0-40) and final (0-60). The database auto-calculates
// total_score and is_passed via generated columns.
func (s *AcademicService) SubmitGrades(ctx context.Context, dto domain.SubmitGradeDTO) (uuid.UUID, error) {
	if err := dto.Validate(); err != nil {
		return uuid.Nil, fmt.Errorf("validate grades: %w", err)
	}
	return s.uow.Grades().Submit(ctx, dto)
}

// ListSubjectsByDepartment returns subjects for a department and academic stage.
func (s *AcademicService) ListSubjectsByDepartment(
	ctx context.Context,
	departmentID uuid.UUID,
	stage int,
) ([]domain.Subject, error) {
	if departmentID == uuid.Nil {
		return nil, domain.NewValidationError("Subject", "department_id", "required")
	}
	if stage <= 0 {
		return nil, domain.NewValidationError("Subject", "stage", "must be a positive integer")
	}
	subjects, err := s.uow.Subjects().ListByDepartment(ctx, departmentID, stage)
	if err != nil {
		return nil, fmt.Errorf("list subjects: %w", err)
	}
	return subjects, nil
}

// PromoteStudents evaluates all students in a department/batch and promotes
// those who passed ALL subjects in their current stage.
//
// Business logic:
//  1. Fetch the list of students who passed every subject (via stored procedure).
//  2. Increment their current_stage by 1 (bulk update).
//  3. All wrapped in a transaction to ensure atomicity.
//
// Returns the number of students promoted.
func (s *AcademicService) PromoteStudents(ctx context.Context, filter domain.PromoteFilter) (int, error) {
	if filter.DepartmentID == uuid.Nil {
		return 0, domain.NewValidationError("Promote", "department_id", "required")
	}
	if filter.BatchID == uuid.Nil {
		return 0, domain.NewValidationError("Promote", "batch_id", "required")
	}
	if filter.AcademicYear == "" {
		return 0, domain.NewValidationError("Promote", "academic_year", "required")
	}

	var promoted int

	err := s.uow.Do(ctx, func(tx domain.UnitOfWork) error {
		// Step 1: Get list of students in this dept/batch at their current stage
		// who passed ALL subjects.
		activeStatus := "active"
		students, err := tx.Students().List(ctx, domain.StudentFilter{
			DepartmentID: &filter.DepartmentID,
			BatchID:      &filter.BatchID,
			Status:       &activeStatus,
			PageSize:     100,
		})
		if err != nil {
			return fmt.Errorf("list students: %w", err)
		}

		if len(students.Items) == 0 {
			return nil // No students to promote.
		}

		// Step 2: For each stage, find who passed all subjects.
		// Group students by current_stage for efficiency.
		stageStudents := make(map[int][]uuid.UUID)
		for _, st := range students.Items {
			stageStudents[st.CurrentStage] = append(stageStudents[st.CurrentStage], st.ID)
		}

		var eligibleIDs []uuid.UUID
		for stage, ids := range stageStudents {
			passedIDs, err := tx.Grades().ListPassedStudentIDs(
				ctx, filter.DepartmentID, filter.BatchID, stage, filter.AcademicYear,
			)
			if err != nil {
				return fmt.Errorf("list passed students stage %d: %w", stage, err)
			}

			// Intersect: only promote students in our list who passed.
			passedSet := make(map[uuid.UUID]bool, len(passedIDs))
			for _, pid := range passedIDs {
				passedSet[pid] = true
			}
			for _, id := range ids {
				if passedSet[id] {
					eligibleIDs = append(eligibleIDs, id)
				}
			}
		}

		if len(eligibleIDs) == 0 {
			return nil
		}

		// Step 3: Bulk promote.
		promoted, err = tx.Students().BulkPromote(ctx, eligibleIDs)
		if err != nil {
			return fmt.Errorf("bulk promote: %w", err)
		}

		return nil
	})

	return promoted, err
}
