-- ========================================================
-- Migration 000002: Stored Procedures / Functions
-- Student Enrollment & Financial Module
-- ========================================================

BEGIN;

-- ========================================================
-- 1. Student Functions
-- ========================================================

-- ---------------------------------------------------------
-- fn_create_student
-- Creates a new student linked to a department and batch.
-- Accepts UUIDs for department/batch, resolves internally.
-- Returns: the new student's public UUID.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_create_student(
    p_department_uuid UUID,
    p_batch_uuid UUID,
    p_full_name VARCHAR,
    p_current_stage INT DEFAULT 1
)
RETURNS UUID
LANGUAGE plpgsql
AS $$
DECLARE
    v_department_id BIGINT;
    v_batch_id BIGINT;
    v_public_id UUID;
BEGIN
    -- Resolve department UUID → BIGINT
    SELECT id INTO v_department_id
    FROM departments
    WHERE public_id = p_department_uuid;

    IF v_department_id IS NULL THEN
        RAISE EXCEPTION 'Department not found: %', p_department_uuid
            USING ERRCODE = 'P0002';
    END IF;

    -- Resolve batch UUID → BIGINT
    SELECT id INTO v_batch_id
    FROM batches
    WHERE public_id = p_batch_uuid;

    IF v_batch_id IS NULL THEN
        RAISE EXCEPTION 'Batch not found: %', p_batch_uuid
            USING ERRCODE = 'P0002';
    END IF;

    -- Validate stage is within department's total_stages
    IF p_current_stage < 1 OR p_current_stage > (
        SELECT total_stages FROM departments WHERE id = v_department_id
    ) THEN
        RAISE EXCEPTION 'Invalid stage % for department %', p_current_stage, p_department_uuid
            USING ERRCODE = '23514'; -- check_violation
    END IF;

    -- Insert the student
    INSERT INTO students (department_id, batch_id, full_name, current_stage)
    VALUES (v_department_id, v_batch_id, p_full_name, p_current_stage)
    RETURNING public_id INTO v_public_id;

    RETURN v_public_id;
END;
$$;


-- ---------------------------------------------------------
-- fn_get_student_by_uuid
-- Fetches a student's full profile with department/batch
-- info joined. Raises P0002 if not found.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_get_student_by_uuid(
    p_student_uuid UUID
)
RETURNS TABLE (
    public_id       UUID,
    department_uuid UUID,
    department_name VARCHAR(150),
    batch_uuid      UUID,
    batch_year      INT,
    full_name       VARCHAR(255),
    current_stage   INT,
    status          VARCHAR(20),
    created_at      TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ
)
LANGUAGE plpgsql STABLE
AS $$
BEGIN
    RETURN QUERY
    SELECT
        s.public_id,
        d.public_id    AS department_uuid,
        d.name         AS department_name,
        b.public_id    AS batch_uuid,
        b.enrollment_year AS batch_year,
        s.full_name,
        s.current_stage,
        s.status,
        s.created_at,
        s.updated_at
    FROM students s
    JOIN departments d ON d.id = s.department_id
    JOIN batches b     ON b.id = s.batch_id
    WHERE s.public_id = p_student_uuid;

    -- Check if any row was returned
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Student not found: %', p_student_uuid
            USING ERRCODE = 'P0002';
    END IF;
END;
$$;


-- ---------------------------------------------------------
-- fn_list_students
-- Cursor-based paginated listing with optional filters.
-- Cursor is the last seen public_id (UUID v7 = time-ordered).
-- Pass NULL cursor for the first page.
-- Request page_size + 1 from application to detect hasMore.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_list_students(
    p_cursor          UUID    DEFAULT NULL,
    p_limit           INT     DEFAULT 20,
    p_department_uuid UUID    DEFAULT NULL,
    p_batch_uuid      UUID    DEFAULT NULL,
    p_status          VARCHAR DEFAULT NULL
)
RETURNS TABLE (
    public_id       UUID,
    department_uuid UUID,
    department_name VARCHAR(150),
    batch_uuid      UUID,
    batch_year      INT,
    full_name       VARCHAR(255),
    current_stage   INT,
    status          VARCHAR(20),
    created_at      TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ
)
LANGUAGE plpgsql STABLE
AS $$
BEGIN
    RETURN QUERY
    SELECT
        s.public_id,
        d.public_id       AS department_uuid,
        d.name            AS department_name,
        b.public_id       AS batch_uuid,
        b.enrollment_year AS batch_year,
        s.full_name,
        s.current_stage,
        s.status,
        s.created_at,
        s.updated_at
    FROM students s
    JOIN departments d ON d.id = s.department_id
    JOIN batches b     ON b.id = s.batch_id
    WHERE
        -- Cursor: skip everything before the cursor UUID
        (p_cursor IS NULL OR s.public_id > p_cursor)
        -- Optional filters
        AND (p_department_uuid IS NULL OR d.public_id = p_department_uuid)
        AND (p_batch_uuid IS NULL OR b.public_id = p_batch_uuid)
        AND (p_status IS NULL OR s.status = p_status::VARCHAR(20))
    ORDER BY s.public_id ASC
    LIMIT p_limit;
END;
$$;


-- ---------------------------------------------------------
-- fn_update_student
-- Partial update: only non-NULL parameters are applied.
-- dept/batch UUIDs are resolved internally if provided.
-- Returns TRUE if a row was updated, raises P0002 otherwise.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_update_student(
    p_student_uuid    UUID,
    p_full_name       VARCHAR DEFAULT NULL,
    p_current_stage   INT     DEFAULT NULL,
    p_status          VARCHAR DEFAULT NULL,
    p_department_uuid UUID    DEFAULT NULL,
    p_batch_uuid      UUID    DEFAULT NULL
)
RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
    v_new_dept_id  BIGINT;
    v_new_batch_id BIGINT;
    v_rows         INT;
BEGIN
    -- Resolve new department if provided
    IF p_department_uuid IS NOT NULL THEN
        SELECT id INTO v_new_dept_id
        FROM departments WHERE public_id = p_department_uuid;

        IF v_new_dept_id IS NULL THEN
            RAISE EXCEPTION 'Department not found: %', p_department_uuid
                USING ERRCODE = 'P0002';
        END IF;
    END IF;

    -- Resolve new batch if provided
    IF p_batch_uuid IS NOT NULL THEN
        SELECT id INTO v_new_batch_id
        FROM batches WHERE public_id = p_batch_uuid;

        IF v_new_batch_id IS NULL THEN
            RAISE EXCEPTION 'Batch not found: %', p_batch_uuid
                USING ERRCODE = 'P0002';
        END IF;
    END IF;

    -- Partial update using COALESCE (NULL params keep old values)
    UPDATE students SET
        full_name     = COALESCE(p_full_name,     full_name),
        current_stage = COALESCE(p_current_stage,  current_stage),
        status        = COALESCE(p_status::VARCHAR(20), status),
        department_id = COALESCE(v_new_dept_id,    department_id),
        batch_id      = COALESCE(v_new_batch_id,   batch_id)
    WHERE public_id = p_student_uuid;

    GET DIAGNOSTICS v_rows = ROW_COUNT;

    IF v_rows = 0 THEN
        RAISE EXCEPTION 'Student not found: %', p_student_uuid
            USING ERRCODE = 'P0002';
    END IF;

    RETURN TRUE;
END;
$$;


-- ========================================================
-- 2. Invoice & Financial Functions
-- ========================================================

-- ---------------------------------------------------------
-- fn_create_invoice
-- Creates a student invoice. Resolves student UUID internally.
-- Returns: the new invoice's public UUID.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_create_invoice(
    p_student_uuid    UUID,
    p_total_amount    DECIMAL(12,2),
    p_discount_amount DECIMAL(12,2) DEFAULT 0,
    p_academic_year   VARCHAR
)
RETURNS UUID
LANGUAGE plpgsql
AS $$
DECLARE
    v_student_id BIGINT;
    v_public_id  UUID;
BEGIN
    -- Resolve student UUID → BIGINT
    SELECT id INTO v_student_id
    FROM students WHERE public_id = p_student_uuid;

    IF v_student_id IS NULL THEN
        RAISE EXCEPTION 'Student not found: %', p_student_uuid
            USING ERRCODE = 'P0002';
    END IF;

    -- Validate amounts
    IF p_total_amount <= 0 THEN
        RAISE EXCEPTION 'Total amount must be positive: %', p_total_amount
            USING ERRCODE = '23514';
    END IF;

    IF p_discount_amount < 0 OR p_discount_amount > p_total_amount THEN
        RAISE EXCEPTION 'Invalid discount amount: % (total: %)', p_discount_amount, p_total_amount
            USING ERRCODE = '23514';
    END IF;

    -- Insert the invoice (net_amount is a generated column)
    INSERT INTO student_invoices (student_id, total_amount, discount_amount, academic_year)
    VALUES (v_student_id, p_total_amount, p_discount_amount, p_academic_year)
    RETURNING public_id INTO v_public_id;

    RETURN v_public_id;
END;
$$;


-- ---------------------------------------------------------
-- fn_get_invoice_by_uuid
-- Fetches an invoice with student info. Raises P0002 if
-- not found.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_get_invoice_by_uuid(
    p_invoice_uuid UUID
)
RETURNS TABLE (
    public_id       UUID,
    student_uuid    UUID,
    student_name    VARCHAR(255),
    total_amount    DECIMAL(12,2),
    discount_amount DECIMAL(12,2),
    net_amount      DECIMAL(12,2),
    status          VARCHAR(20),
    academic_year   VARCHAR(20),
    created_at      TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ
)
LANGUAGE plpgsql STABLE
AS $$
BEGIN
    RETURN QUERY
    SELECT
        i.public_id,
        s.public_id     AS student_uuid,
        s.full_name     AS student_name,
        i.total_amount,
        i.discount_amount,
        i.net_amount,
        i.status,
        i.academic_year,
        i.created_at,
        i.updated_at
    FROM student_invoices i
    JOIN students s ON s.id = i.student_id
    WHERE i.public_id = p_invoice_uuid;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Invoice not found: %', p_invoice_uuid
            USING ERRCODE = 'P0002';
    END IF;
END;
$$;


-- ---------------------------------------------------------
-- fn_list_invoices_by_student
-- Returns all invoices for a student, ordered by creation.
-- Cursor-based pagination using invoice public_id.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_list_invoices_by_student(
    p_student_uuid UUID,
    p_cursor       UUID    DEFAULT NULL,
    p_limit        INT     DEFAULT 20,
    p_status       VARCHAR DEFAULT NULL
)
RETURNS TABLE (
    public_id       UUID,
    student_uuid    UUID,
    student_name    VARCHAR(255),
    total_amount    DECIMAL(12,2),
    discount_amount DECIMAL(12,2),
    net_amount      DECIMAL(12,2),
    status          VARCHAR(20),
    academic_year   VARCHAR(20),
    created_at      TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ
)
LANGUAGE plpgsql STABLE
AS $$
DECLARE
    v_student_id BIGINT;
BEGIN
    -- Resolve student UUID → BIGINT
    SELECT id INTO v_student_id
    FROM students WHERE public_id = p_student_uuid;

    IF v_student_id IS NULL THEN
        RAISE EXCEPTION 'Student not found: %', p_student_uuid
            USING ERRCODE = 'P0002';
    END IF;

    RETURN QUERY
    SELECT
        i.public_id,
        s.public_id     AS student_uuid,
        s.full_name     AS student_name,
        i.total_amount,
        i.discount_amount,
        i.net_amount,
        i.status,
        i.academic_year,
        i.created_at,
        i.updated_at
    FROM student_invoices i
    JOIN students s ON s.id = i.student_id
    WHERE
        i.student_id = v_student_id
        AND (p_cursor IS NULL OR i.public_id > p_cursor)
        AND (p_status IS NULL OR i.status = p_status::VARCHAR(20))
    ORDER BY i.public_id ASC
    LIMIT p_limit;
END;
$$;


-- ---------------------------------------------------------
-- fn_apply_discount_to_student
-- Links a discount to a specific student via
-- discount_allocations. Resolves both UUIDs internally.
-- Returns: the new allocation's public UUID.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_apply_discount_to_student(
    p_student_uuid  UUID,
    p_discount_uuid UUID
)
RETURNS UUID
LANGUAGE plpgsql
AS $$
DECLARE
    v_student_id  BIGINT;
    v_discount_id BIGINT;
    v_public_id   UUID;
BEGIN
    -- Resolve student UUID → BIGINT
    SELECT id INTO v_student_id
    FROM students WHERE public_id = p_student_uuid;

    IF v_student_id IS NULL THEN
        RAISE EXCEPTION 'Student not found: %', p_student_uuid
            USING ERRCODE = 'P0002';
    END IF;

    -- Resolve discount UUID → BIGINT
    SELECT id INTO v_discount_id
    FROM discounts WHERE public_id = p_discount_uuid;

    IF v_discount_id IS NULL THEN
        RAISE EXCEPTION 'Discount not found: %', p_discount_uuid
            USING ERRCODE = 'P0002';
    END IF;

    -- Create the allocation (target = student)
    INSERT INTO discount_allocations (discount_id, target_student_id)
    VALUES (v_discount_id, v_student_id)
    RETURNING public_id INTO v_public_id;

    RETURN v_public_id;
END;
$$;

COMMIT;
