-- ========================================================
-- Migration 000004: Extended Module Stored Procedures
-- Academic, Financial, Identity operations
-- ========================================================
BEGIN;

-- Add public_id to roles (needed for UUID-based API access)
ALTER TABLE roles ADD COLUMN IF NOT EXISTS public_id UUID UNIQUE DEFAULT uuid_generate_v7();
UPDATE roles SET public_id = uuid_generate_v7() WHERE public_id IS NULL;
ALTER TABLE roles ALTER COLUMN public_id SET NOT NULL;

-- ========================================================
-- ACADEMIC: Subjects
-- ========================================================

CREATE OR REPLACE FUNCTION fn_create_subject(
    p_dept_uuid UUID, p_batch_uuid UUID,
    p_name VARCHAR, p_code VARCHAR,
    p_stage INT, p_semester INT, p_units INT
) RETURNS UUID LANGUAGE plpgsql AS $$
DECLARE
    v_dept_id BIGINT; v_batch_id BIGINT; v_new_id UUID;
BEGIN
    SELECT id INTO v_dept_id FROM departments WHERE public_id = p_dept_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Department not found: %', p_dept_uuid USING ERRCODE = 'P0002'; END IF;
    SELECT id INTO v_batch_id FROM batches WHERE public_id = p_batch_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Batch not found: %', p_batch_uuid USING ERRCODE = 'P0002'; END IF;

    INSERT INTO subjects (department_id, batch_id, name, code, stage_number, semester, units)
    VALUES (v_dept_id, v_batch_id, p_name, p_code, p_stage, p_semester, p_units)
    RETURNING public_id INTO v_new_id;
    RETURN v_new_id;
END; $$;

CREATE OR REPLACE FUNCTION fn_get_subject_by_uuid(p_uuid UUID)
RETURNS TABLE(
    out_id UUID, out_dept_id UUID, out_dept_name VARCHAR,
    out_batch_id UUID, out_batch_year INT,
    out_name VARCHAR, out_code VARCHAR,
    out_stage INT, out_semester INT, out_units INT
) LANGUAGE plpgsql AS $$
BEGIN
    RETURN QUERY
    SELECT s.public_id, d.public_id, d.name, b.public_id, b.enrollment_year,
           s.name, s.code, s.stage_number, s.semester, s.units
    FROM subjects s
    JOIN departments d ON d.id = s.department_id
    JOIN batches b ON b.id = s.batch_id
    WHERE s.public_id = p_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Subject not found: %', p_uuid USING ERRCODE = 'P0002'; END IF;
END; $$;

CREATE OR REPLACE FUNCTION fn_list_subjects_by_dept(p_dept_uuid UUID, p_stage INT)
RETURNS TABLE(
    out_id UUID, out_dept_id UUID, out_dept_name VARCHAR,
    out_batch_id UUID, out_batch_year INT,
    out_name VARCHAR, out_code VARCHAR,
    out_stage INT, out_semester INT, out_units INT
) LANGUAGE plpgsql AS $$
DECLARE v_dept_id BIGINT;
BEGIN
    SELECT id INTO v_dept_id FROM departments WHERE public_id = p_dept_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Department not found: %', p_dept_uuid USING ERRCODE = 'P0002'; END IF;

    RETURN QUERY
    SELECT s.public_id, d.public_id, d.name, b.public_id, b.enrollment_year,
           s.name, s.code, s.stage_number, s.semester, s.units
    FROM subjects s
    JOIN departments d ON d.id = s.department_id
    JOIN batches b ON b.id = s.batch_id
    WHERE s.department_id = v_dept_id AND s.stage_number = p_stage
    ORDER BY s.semester, s.name;
END; $$;

-- ========================================================
-- ACADEMIC: Grades
-- ========================================================

CREATE OR REPLACE FUNCTION fn_record_grade(
    p_student_uuid UUID, p_subject_uuid UUID,
    p_midterm DECIMAL, p_final DECIMAL, p_year VARCHAR
) RETURNS UUID LANGUAGE plpgsql AS $$
DECLARE
    v_student_id BIGINT; v_subject_id BIGINT; v_new_id UUID;
BEGIN
    SELECT id INTO v_student_id FROM students WHERE public_id = p_student_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Student not found: %', p_student_uuid USING ERRCODE = 'P0002'; END IF;
    SELECT id INTO v_subject_id FROM subjects WHERE public_id = p_subject_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Subject not found: %', p_subject_uuid USING ERRCODE = 'P0002'; END IF;

    INSERT INTO student_grades (student_id, subject_id, midterm_score, final_score, academic_year)
    VALUES (v_student_id, v_subject_id, p_midterm, p_final, p_year)
    ON CONFLICT (student_id, subject_id, academic_year)
    DO UPDATE SET midterm_score = EXCLUDED.midterm_score, final_score = EXCLUDED.final_score
    RETURNING public_id INTO v_new_id;
    RETURN v_new_id;
END; $$;

CREATE OR REPLACE FUNCTION fn_get_grades_by_student(p_student_uuid UUID, p_year VARCHAR)
RETURNS TABLE(
    out_id UUID, out_student_id UUID, out_student_name VARCHAR,
    out_subject_id UUID, out_subject_name VARCHAR,
    out_midterm DECIMAL, out_final DECIMAL, out_total DECIMAL,
    out_passed BOOLEAN, out_year VARCHAR
) LANGUAGE plpgsql AS $$
DECLARE v_student_id BIGINT;
BEGIN
    SELECT id INTO v_student_id FROM students WHERE public_id = p_student_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Student not found: %', p_student_uuid USING ERRCODE = 'P0002'; END IF;

    RETURN QUERY
    SELECT sg.public_id, s.public_id, s.full_name, sub.public_id, sub.name,
           sg.midterm_score, sg.final_score, sg.total_score, sg.is_passed, sg.academic_year
    FROM student_grades sg
    JOIN students s ON s.id = sg.student_id
    JOIN subjects sub ON sub.id = sg.subject_id
    WHERE sg.student_id = v_student_id
      AND (p_year = '' OR sg.academic_year = p_year)
    ORDER BY sg.academic_year DESC, sub.name;
END; $$;

-- Students who passed ALL subjects in a dept/batch/stage/year
CREATE OR REPLACE FUNCTION fn_list_passed_student_ids(
    p_dept_uuid UUID, p_batch_uuid UUID, p_stage INT, p_year VARCHAR
) RETURNS TABLE(out_student_uuid UUID) LANGUAGE plpgsql AS $$
DECLARE v_dept_id BIGINT; v_batch_id BIGINT;
BEGIN
    SELECT id INTO v_dept_id FROM departments WHERE public_id = p_dept_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Department not found' USING ERRCODE = 'P0002'; END IF;
    SELECT id INTO v_batch_id FROM batches WHERE public_id = p_batch_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Batch not found' USING ERRCODE = 'P0002'; END IF;

    RETURN QUERY
    SELECT s.public_id
    FROM students s
    WHERE s.department_id = v_dept_id AND s.batch_id = v_batch_id
      AND s.current_stage = p_stage AND s.status = 'active'
      AND NOT EXISTS (
          SELECT 1 FROM subjects sub
          WHERE sub.department_id = v_dept_id AND sub.batch_id = v_batch_id
            AND sub.stage_number = p_stage
            AND NOT EXISTS (
                SELECT 1 FROM student_grades sg
                WHERE sg.student_id = s.id AND sg.subject_id = sub.id
                  AND sg.academic_year = p_year AND sg.is_passed = true
            )
      );
END; $$;

-- Bulk promote: increment current_stage for given student UUIDs
CREATE OR REPLACE FUNCTION fn_bulk_promote_students(p_student_uuids UUID[])
RETURNS INT LANGUAGE plpgsql AS $$
DECLARE v_count INT;
BEGIN
    UPDATE students SET current_stage = current_stage + 1
    WHERE public_id = ANY(p_student_uuids) AND status = 'active';
    GET DIAGNOSTICS v_count = ROW_COUNT;
    RETURN v_count;
END; $$;

-- ========================================================
-- FINANCIAL: Tuitions
-- ========================================================

CREATE OR REPLACE FUNCTION fn_upsert_tuition(
    p_dept_uuid UUID, p_stage INT, p_amount DECIMAL, p_year VARCHAR
) RETURNS VOID LANGUAGE plpgsql AS $$
DECLARE v_dept_id BIGINT;
BEGIN
    SELECT id INTO v_dept_id FROM departments WHERE public_id = p_dept_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Department not found' USING ERRCODE = 'P0002'; END IF;

    INSERT INTO tuitions (department_id, stage_number, base_amount, academic_year)
    VALUES (v_dept_id, p_stage, p_amount, p_year)
    ON CONFLICT (department_id, stage_number, academic_year)
    DO UPDATE SET base_amount = EXCLUDED.base_amount;
END; $$;

CREATE OR REPLACE FUNCTION fn_get_tuition_amount(p_dept_uuid UUID, p_stage INT, p_year VARCHAR)
RETURNS DECIMAL LANGUAGE plpgsql AS $$
DECLARE v_dept_id BIGINT; v_amount DECIMAL;
BEGIN
    SELECT id INTO v_dept_id FROM departments WHERE public_id = p_dept_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Department not found' USING ERRCODE = 'P0002'; END IF;

    SELECT base_amount INTO v_amount FROM tuitions
    WHERE department_id = v_dept_id AND stage_number = p_stage AND academic_year = p_year;
    IF NOT FOUND THEN RAISE EXCEPTION 'Tuition not found' USING ERRCODE = 'P0002'; END IF;
    RETURN v_amount;
END; $$;

-- ========================================================
-- FINANCIAL: Payments & Invoice Status
-- ========================================================

CREATE OR REPLACE FUNCTION fn_create_payment(
    p_invoice_uuid UUID, p_amount DECIMAL, p_method VARCHAR, p_receipt VARCHAR
) RETURNS UUID LANGUAGE plpgsql AS $$
DECLARE v_invoice_id BIGINT; v_new_id UUID;
BEGIN
    SELECT id INTO v_invoice_id FROM student_invoices WHERE public_id = p_invoice_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Invoice not found: %', p_invoice_uuid USING ERRCODE = 'P0002'; END IF;

    INSERT INTO payments (invoice_id, amount_paid, payment_method, receipt_number)
    VALUES (v_invoice_id, p_amount, p_method, p_receipt)
    RETURNING public_id INTO v_new_id;
    RETURN v_new_id;
END; $$;

CREATE OR REPLACE FUNCTION fn_sum_payments_by_invoice(p_invoice_uuid UUID)
RETURNS DECIMAL LANGUAGE plpgsql AS $$
DECLARE v_invoice_id BIGINT; v_total DECIMAL;
BEGIN
    SELECT id INTO v_invoice_id FROM student_invoices WHERE public_id = p_invoice_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Invoice not found' USING ERRCODE = 'P0002'; END IF;

    SELECT COALESCE(SUM(amount_paid), 0) INTO v_total FROM payments WHERE invoice_id = v_invoice_id;
    RETURN v_total;
END; $$;

CREATE OR REPLACE FUNCTION fn_update_invoice_status(p_invoice_uuid UUID, p_status VARCHAR)
RETURNS BOOLEAN LANGUAGE plpgsql AS $$
DECLARE v_invoice_id BIGINT;
BEGIN
    SELECT id INTO v_invoice_id FROM student_invoices WHERE public_id = p_invoice_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Invoice not found' USING ERRCODE = 'P0002'; END IF;

    UPDATE student_invoices SET status = p_status WHERE id = v_invoice_id;
    RETURN TRUE;
END; $$;

-- ========================================================
-- FINANCIAL: Discounts
-- ========================================================

CREATE OR REPLACE FUNCTION fn_create_discount(p_name VARCHAR, p_type VARCHAR, p_value DECIMAL)
RETURNS UUID LANGUAGE plpgsql AS $$
DECLARE v_new_id UUID;
BEGIN
    INSERT INTO discounts (name, discount_type, value)
    VALUES (p_name, p_type, p_value)
    RETURNING public_id INTO v_new_id;
    RETURN v_new_id;
END; $$;

CREATE OR REPLACE FUNCTION fn_allocate_discount(
    p_discount_uuid UUID, p_target_type VARCHAR, p_target_uuid UUID
) RETURNS UUID LANGUAGE plpgsql AS $$
DECLARE
    v_discount_id BIGINT; v_target_id BIGINT; v_new_id UUID;
BEGIN
    SELECT id INTO v_discount_id FROM discounts WHERE public_id = p_discount_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Discount not found' USING ERRCODE = 'P0002'; END IF;

    IF p_target_type = 'student' THEN
        SELECT id INTO v_target_id FROM students WHERE public_id = p_target_uuid;
        IF NOT FOUND THEN RAISE EXCEPTION 'Student not found' USING ERRCODE = 'P0002'; END IF;
        INSERT INTO discount_allocations (discount_id, target_student_id)
        VALUES (v_discount_id, v_target_id) RETURNING public_id INTO v_new_id;

    ELSIF p_target_type = 'department' THEN
        SELECT id INTO v_target_id FROM departments WHERE public_id = p_target_uuid;
        IF NOT FOUND THEN RAISE EXCEPTION 'Department not found' USING ERRCODE = 'P0002'; END IF;
        INSERT INTO discount_allocations (discount_id, target_department_id)
        VALUES (v_discount_id, v_target_id) RETURNING public_id INTO v_new_id;

    ELSIF p_target_type = 'batch' THEN
        SELECT id INTO v_target_id FROM batches WHERE public_id = p_target_uuid;
        IF NOT FOUND THEN RAISE EXCEPTION 'Batch not found' USING ERRCODE = 'P0002'; END IF;
        INSERT INTO discount_allocations (discount_id, target_batch_id)
        VALUES (v_discount_id, v_target_id) RETURNING public_id INTO v_new_id;

    ELSE
        RAISE EXCEPTION 'Invalid target type: %', p_target_type USING ERRCODE = '23514';
    END IF;

    RETURN v_new_id;
END; $$;

-- ========================================================
-- IDENTITY: Employees & Users
-- ========================================================

CREATE OR REPLACE FUNCTION fn_create_employee(p_dept_uuid UUID, p_name VARCHAR, p_title VARCHAR)
RETURNS UUID LANGUAGE plpgsql AS $$
DECLARE v_dept_id BIGINT; v_new_id UUID;
BEGIN
    SELECT id INTO v_dept_id FROM departments WHERE public_id = p_dept_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Department not found' USING ERRCODE = 'P0002'; END IF;

    INSERT INTO employees (department_id, full_name, job_title)
    VALUES (v_dept_id, p_name, p_title)
    RETURNING public_id INTO v_new_id;
    RETURN v_new_id;
END; $$;

CREATE OR REPLACE FUNCTION fn_get_employee_by_uuid(p_uuid UUID)
RETURNS TABLE(
    out_id UUID, out_dept_id UUID, out_dept_name VARCHAR,
    out_name VARCHAR, out_title VARCHAR, out_hire DATE,
    out_status VARCHAR, out_created TIMESTAMPTZ, out_updated TIMESTAMPTZ
) LANGUAGE plpgsql AS $$
BEGIN
    RETURN QUERY
    SELECT e.public_id, d.public_id, d.name, e.full_name, e.job_title,
           e.hire_date, e.status, e.created_at, e.updated_at
    FROM employees e
    JOIN departments d ON d.id = e.department_id
    WHERE e.public_id = p_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Employee not found' USING ERRCODE = 'P0002'; END IF;
END; $$;

CREATE OR REPLACE FUNCTION fn_create_user(
    p_username VARCHAR, p_password_hash VARCHAR,
    p_employee_uuid UUID, p_student_uuid UUID
) RETURNS UUID LANGUAGE plpgsql AS $$
DECLARE v_emp_id BIGINT; v_stu_id BIGINT; v_new_id UUID;
BEGIN
    IF p_employee_uuid IS NOT NULL THEN
        SELECT id INTO v_emp_id FROM employees WHERE public_id = p_employee_uuid;
        IF NOT FOUND THEN RAISE EXCEPTION 'Employee not found' USING ERRCODE = 'P0002'; END IF;
    END IF;
    IF p_student_uuid IS NOT NULL THEN
        SELECT id INTO v_stu_id FROM students WHERE public_id = p_student_uuid;
        IF NOT FOUND THEN RAISE EXCEPTION 'Student not found' USING ERRCODE = 'P0002'; END IF;
    END IF;

    INSERT INTO users (username, password_hash, employee_id, student_id)
    VALUES (p_username, p_password_hash, v_emp_id, v_stu_id)
    RETURNING public_id INTO v_new_id;
    RETURN v_new_id;
END; $$;

CREATE OR REPLACE FUNCTION fn_get_user_by_uuid(p_uuid UUID)
RETURNS TABLE(
    out_id UUID, out_username VARCHAR,
    out_emp_id UUID, out_stu_id UUID,
    out_active BOOLEAN, out_created TIMESTAMPTZ, out_updated TIMESTAMPTZ
) LANGUAGE plpgsql AS $$
BEGIN
    RETURN QUERY
    SELECT u.public_id, u.username,
           e.public_id, s.public_id,
           u.is_active, u.created_at, u.updated_at
    FROM users u
    LEFT JOIN employees e ON e.id = u.employee_id
    LEFT JOIN students s ON s.id = u.student_id
    WHERE u.public_id = p_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'User not found' USING ERRCODE = 'P0002'; END IF;
END; $$;

CREATE OR REPLACE FUNCTION fn_assign_role_to_user(p_user_uuid UUID, p_role_uuid UUID)
RETURNS VOID LANGUAGE plpgsql AS $$
DECLARE v_user_id BIGINT; v_role_id BIGINT;
BEGIN
    SELECT id INTO v_user_id FROM users WHERE public_id = p_user_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'User not found' USING ERRCODE = 'P0002'; END IF;
    SELECT id INTO v_role_id FROM roles WHERE public_id = p_role_uuid;
    IF NOT FOUND THEN RAISE EXCEPTION 'Role not found' USING ERRCODE = 'P0002'; END IF;

    INSERT INTO user_roles (user_id, role_id) VALUES (v_user_id, v_role_id)
    ON CONFLICT DO NOTHING;
END; $$;

COMMIT;
