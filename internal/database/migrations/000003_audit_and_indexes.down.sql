-- ========================================================
-- Migration 000003: Rollback — Remove audit triggers, constraints, indexes
-- ========================================================

BEGIN;

-- ========================================================
-- 1. Drop audit triggers
-- ========================================================
DROP TRIGGER IF EXISTS trg_audit_discount_allocations ON discount_allocations;
DROP TRIGGER IF EXISTS trg_audit_students ON students;
DROP TRIGGER IF EXISTS trg_audit_payments ON payments;
DROP TRIGGER IF EXISTS trg_audit_student_invoices ON student_invoices;
DROP TRIGGER IF EXISTS trg_audit_student_grades ON student_grades;

-- Drop the audit function
DROP FUNCTION IF EXISTS fn_log_audit_event();

-- ========================================================
-- 2. Drop CHECK constraints
-- ========================================================
ALTER TABLE departments DROP CONSTRAINT IF EXISTS chk_departments_stages_positive;
ALTER TABLE students DROP CONSTRAINT IF EXISTS chk_students_stage_positive;
ALTER TABLE discounts DROP CONSTRAINT IF EXISTS chk_discounts_value_positive;
ALTER TABLE tuitions DROP CONSTRAINT IF EXISTS chk_tuitions_stage_positive;
ALTER TABLE tuitions DROP CONSTRAINT IF EXISTS chk_tuitions_amount_positive;
ALTER TABLE payments DROP CONSTRAINT IF EXISTS chk_payments_amount_positive;
ALTER TABLE student_invoices DROP CONSTRAINT IF EXISTS chk_invoices_discount_not_exceed_total;
ALTER TABLE student_invoices DROP CONSTRAINT IF EXISTS chk_invoices_discount_non_negative;
ALTER TABLE student_invoices DROP CONSTRAINT IF EXISTS chk_invoices_total_positive;
ALTER TABLE student_grades DROP CONSTRAINT IF EXISTS chk_grades_final_range;
ALTER TABLE student_grades DROP CONSTRAINT IF EXISTS chk_grades_midterm_range;
ALTER TABLE subjects DROP CONSTRAINT IF EXISTS chk_subjects_stage_positive;
ALTER TABLE subjects DROP CONSTRAINT IF EXISTS chk_subjects_semester_valid;
ALTER TABLE subjects DROP CONSTRAINT IF EXISTS chk_subjects_units_positive;

-- ========================================================
-- 3. Revert ON DELETE rules back to CASCADE
-- ========================================================
ALTER TABLE payments
    DROP CONSTRAINT IF EXISTS payments_invoice_id_fkey,
    ADD CONSTRAINT payments_invoice_id_fkey
        FOREIGN KEY (invoice_id) REFERENCES student_invoices(id) ON DELETE CASCADE;

ALTER TABLE student_grades
    DROP CONSTRAINT IF EXISTS student_grades_subject_id_fkey,
    ADD CONSTRAINT student_grades_subject_id_fkey
        FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE;

ALTER TABLE student_grades
    DROP CONSTRAINT IF EXISTS student_grades_student_id_fkey,
    ADD CONSTRAINT student_grades_student_id_fkey
        FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

ALTER TABLE student_invoices
    DROP CONSTRAINT IF EXISTS student_invoices_student_id_fkey,
    ADD CONSTRAINT student_invoices_student_id_fkey
        FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

ALTER TABLE tuitions
    DROP CONSTRAINT IF EXISTS tuitions_department_id_fkey,
    ADD CONSTRAINT tuitions_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES departments(id) ON DELETE CASCADE;

ALTER TABLE subjects
    DROP CONSTRAINT IF EXISTS subjects_batch_id_fkey,
    ADD CONSTRAINT subjects_batch_id_fkey
        FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE;

ALTER TABLE subjects
    DROP CONSTRAINT IF EXISTS subjects_department_id_fkey,
    ADD CONSTRAINT subjects_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES departments(id) ON DELETE CASCADE;

-- ========================================================
-- 4. Drop additional indexes
-- ========================================================
DROP INDEX IF EXISTS idx_invoices_student_status;
DROP INDEX IF EXISTS idx_payments_date;
DROP INDEX IF EXISTS idx_grades_academic_year;
DROP INDEX IF EXISTS idx_tuitions_department;
DROP INDEX IF EXISTS idx_discount_alloc_batch;
DROP INDEX IF EXISTS idx_discount_alloc_department;
DROP INDEX IF EXISTS idx_discount_alloc_student;

COMMIT;
