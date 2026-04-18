-- ========================================================
-- Migration 000003: Audit Triggers, Safety Constraints & Missing Indexes
-- Final hardening pass before production.
-- ========================================================

BEGIN;

-- ========================================================
-- 1. ADDITIONAL INDEXES
-- ========================================================
-- public_id columns already have UNIQUE constraints (which create
-- implicit B-Tree indexes), so no extra indexes are needed for UUID lookups.
--
-- The following indexes cover FK columns and filter patterns that were
-- missing from migration 000001.

-- discount_allocations: target FK columns (polymorphic targets)
CREATE INDEX idx_discount_alloc_student ON discount_allocations(target_student_id)
    WHERE target_student_id IS NOT NULL;
CREATE INDEX idx_discount_alloc_department ON discount_allocations(target_department_id)
    WHERE target_department_id IS NOT NULL;
CREATE INDEX idx_discount_alloc_batch ON discount_allocations(target_batch_id)
    WHERE target_batch_id IS NOT NULL;

-- tuitions: lookup by department (for invoice generation)
CREATE INDEX idx_tuitions_department ON tuitions(department_id);

-- student_grades: composite for academic transcript queries
CREATE INDEX idx_grades_academic_year ON student_grades(academic_year);

-- payments: date-range queries for financial reports
CREATE INDEX idx_payments_date ON payments(payment_date);

-- student_invoices: composite for "unpaid invoices by year" queries
CREATE INDEX idx_invoices_student_status ON student_invoices(student_id, status);

-- ========================================================
-- 2. ON DELETE SAFETY — Tighten cascading rules
-- ========================================================
-- Problem: subjects and tuitions use ON DELETE CASCADE on department_id.
-- This means deleting a department silently deletes all its subjects,
-- tuitions, and transitively all grades. This is catastrophic.
--
-- Fix: Change to RESTRICT — forces admin to handle dependencies first.

-- subjects.department_id: CASCADE → RESTRICT
ALTER TABLE subjects
    DROP CONSTRAINT IF EXISTS subjects_department_id_fkey,
    ADD CONSTRAINT subjects_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES departments(id) ON DELETE RESTRICT;

-- subjects.batch_id: CASCADE → RESTRICT
ALTER TABLE subjects
    DROP CONSTRAINT IF EXISTS subjects_batch_id_fkey,
    ADD CONSTRAINT subjects_batch_id_fkey
        FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE RESTRICT;

-- tuitions.department_id: CASCADE → RESTRICT
ALTER TABLE tuitions
    DROP CONSTRAINT IF EXISTS tuitions_department_id_fkey,
    ADD CONSTRAINT tuitions_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES departments(id) ON DELETE RESTRICT;

-- student_invoices.student_id: CASCADE → RESTRICT
-- Deleting a student must NOT silently destroy their financial records.
ALTER TABLE student_invoices
    DROP CONSTRAINT IF EXISTS student_invoices_student_id_fkey,
    ADD CONSTRAINT student_invoices_student_id_fkey
        FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT;

-- student_grades.student_id: CASCADE → RESTRICT
-- Academic records must be preserved.
ALTER TABLE student_grades
    DROP CONSTRAINT IF EXISTS student_grades_student_id_fkey,
    ADD CONSTRAINT student_grades_student_id_fkey
        FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE RESTRICT;

-- student_grades.subject_id: CASCADE → RESTRICT
ALTER TABLE student_grades
    DROP CONSTRAINT IF EXISTS student_grades_subject_id_fkey,
    ADD CONSTRAINT student_grades_subject_id_fkey
        FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE RESTRICT;

-- payments.invoice_id: CASCADE → RESTRICT
-- Payment records are financial documents — never silently delete.
ALTER TABLE payments
    DROP CONSTRAINT IF EXISTS payments_invoice_id_fkey,
    ADD CONSTRAINT payments_invoice_id_fkey
        FOREIGN KEY (invoice_id) REFERENCES student_invoices(id) ON DELETE RESTRICT;

-- ========================================================
-- 3. CHECK CONSTRAINTS — Business rule enforcement
-- ========================================================

-- Subjects: units must be positive
ALTER TABLE subjects
    ADD CONSTRAINT chk_subjects_units_positive
        CHECK (units > 0);

-- Subjects: valid semester (1 or 2)
ALTER TABLE subjects
    ADD CONSTRAINT chk_subjects_semester_valid
        CHECK (semester IN (1, 2));

-- Subjects: valid stage number
ALTER TABLE subjects
    ADD CONSTRAINT chk_subjects_stage_positive
        CHECK (stage_number > 0);

-- Student grades: score ranges (0-50 for midterm, 0-50 for final)
ALTER TABLE student_grades
    ADD CONSTRAINT chk_grades_midterm_range
        CHECK (midterm_score >= 0 AND midterm_score <= 50);

ALTER TABLE student_grades
    ADD CONSTRAINT chk_grades_final_range
        CHECK (final_score >= 0 AND final_score <= 50);

-- Invoices: amounts must be non-negative
ALTER TABLE student_invoices
    ADD CONSTRAINT chk_invoices_total_positive
        CHECK (total_amount > 0);

ALTER TABLE student_invoices
    ADD CONSTRAINT chk_invoices_discount_non_negative
        CHECK (discount_amount >= 0);

ALTER TABLE student_invoices
    ADD CONSTRAINT chk_invoices_discount_not_exceed_total
        CHECK (discount_amount <= total_amount);

-- Payments: amount must be positive
ALTER TABLE payments
    ADD CONSTRAINT chk_payments_amount_positive
        CHECK (amount_paid > 0);

-- Tuitions: base amount must be positive
ALTER TABLE tuitions
    ADD CONSTRAINT chk_tuitions_amount_positive
        CHECK (base_amount > 0);

-- Tuitions: valid stage number
ALTER TABLE tuitions
    ADD CONSTRAINT chk_tuitions_stage_positive
        CHECK (stage_number > 0);

-- Discounts: value must be positive
ALTER TABLE discounts
    ADD CONSTRAINT chk_discounts_value_positive
        CHECK (value > 0);

-- Students: valid stage number
ALTER TABLE students
    ADD CONSTRAINT chk_students_stage_positive
        CHECK (current_stage > 0);

-- Departments: valid total stages
ALTER TABLE departments
    ADD CONSTRAINT chk_departments_stages_positive
        CHECK (total_stages > 0);

-- ========================================================
-- 4. AUTONOMOUS AUDIT TRIGGER
-- ========================================================
-- A single reusable trigger function that automatically logs INSERT,
-- UPDATE, and DELETE on any attached table. Captures full row data
-- as JSONB for forensic analysis.
--
-- Design:
--   - Uses TG_TABLE_NAME and TG_OP (built-in trigger variables)
--   - INSERT: old_data = NULL, new_data = NEW
--   - UPDATE: old_data = OLD, new_data = NEW (only if data changed)
--   - DELETE: old_data = OLD, new_data = NULL
--   - changed_by: extracted from current_setting('app.current_user_id')
--     (set by the application at connection/transaction level)
--   - Skips UPDATE if no columns actually changed (reduces noise)

CREATE OR REPLACE FUNCTION fn_log_audit_event()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
AS $$
DECLARE
    v_old_data  JSONB := NULL;
    v_new_data  JSONB := NULL;
    v_record_id BIGINT;
    v_user_id   BIGINT := NULL;
BEGIN
    -- Attempt to read the current user from session variable.
    -- The application sets this via: SET LOCAL app.current_user_id = '123';
    BEGIN
        v_user_id := current_setting('app.current_user_id', true)::BIGINT;
    EXCEPTION WHEN OTHERS THEN
        v_user_id := NULL; -- Not set or invalid — system operation.
    END;

    IF TG_OP = 'INSERT' THEN
        v_new_data  := to_jsonb(NEW);
        v_record_id := NEW.id;

    ELSIF TG_OP = 'UPDATE' THEN
        v_old_data  := to_jsonb(OLD);
        v_new_data  := to_jsonb(NEW);
        v_record_id := NEW.id;

        -- Skip if nothing actually changed (prevents noise from no-op updates).
        IF v_old_data = v_new_data THEN
            RETURN NEW;
        END IF;

    ELSIF TG_OP = 'DELETE' THEN
        v_old_data  := to_jsonb(OLD);
        v_record_id := OLD.id;
    END IF;

    INSERT INTO audit_logs (table_name, record_id, action, old_data, new_data, changed_by)
    VALUES (TG_TABLE_NAME, v_record_id, TG_OP, v_old_data, v_new_data, v_user_id);

    -- Return the appropriate row to continue the operation.
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;


-- ========================================================
-- 5. ATTACH AUDIT TRIGGERS to sensitive tables
-- ========================================================

-- student_grades: academic records are critically sensitive.
CREATE TRIGGER trg_audit_student_grades
    AFTER INSERT OR UPDATE OR DELETE ON student_grades
    FOR EACH ROW EXECUTE FUNCTION fn_log_audit_event();

-- student_invoices: financial records must have full audit trail.
CREATE TRIGGER trg_audit_student_invoices
    AFTER INSERT OR UPDATE OR DELETE ON student_invoices
    FOR EACH ROW EXECUTE FUNCTION fn_log_audit_event();

-- payments: every payment event must be logged.
CREATE TRIGGER trg_audit_payments
    AFTER INSERT OR UPDATE OR DELETE ON payments
    FOR EACH ROW EXECUTE FUNCTION fn_log_audit_event();

-- students: enrollment status changes are auditable.
CREATE TRIGGER trg_audit_students
    AFTER INSERT OR UPDATE OR DELETE ON students
    FOR EACH ROW EXECUTE FUNCTION fn_log_audit_event();

-- discount_allocations: who got a discount and when.
CREATE TRIGGER trg_audit_discount_allocations
    AFTER INSERT OR UPDATE OR DELETE ON discount_allocations
    FOR EACH ROW EXECUTE FUNCTION fn_log_audit_event();

COMMIT;
