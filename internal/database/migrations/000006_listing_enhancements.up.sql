BEGIN;

-- Replace fn_list_students with optional name + stage filters
DROP FUNCTION IF EXISTS fn_list_students(UUID, INT, UUID, UUID, VARCHAR);

CREATE OR REPLACE FUNCTION fn_list_students(
    p_cursor          UUID    DEFAULT NULL,
    p_limit           INT     DEFAULT 20,
    p_department_uuid UUID    DEFAULT NULL,
    p_batch_uuid      UUID    DEFAULT NULL,
    p_status          VARCHAR DEFAULT NULL,
    p_name_search     VARCHAR DEFAULT NULL,
    p_stage           INT     DEFAULT NULL
)
RETURNS TABLE (
    public_id         UUID,
    department_uuid   UUID,
    department_name   VARCHAR(150),
    batch_uuid        UUID,
    batch_year        INT,
    full_name         VARCHAR(255),
    current_stage     INT,
    status            VARCHAR(20),
    created_at        TIMESTAMPTZ,
    updated_at        TIMESTAMPTZ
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
        (p_cursor IS NULL OR s.public_id > p_cursor)
        AND (p_department_uuid IS NULL OR d.public_id = p_department_uuid)
        AND (p_batch_uuid IS NULL OR b.public_id = p_batch_uuid)
        AND (p_status IS NULL OR s.status = p_status::VARCHAR(20))
        AND (p_stage IS NULL OR s.current_stage = p_stage)
        AND (
            p_name_search IS NULL
            OR trim(p_name_search) = ''
            OR s.full_name ILIKE '%' || trim(p_name_search) || '%'
        )
    ORDER BY s.public_id ASC
    LIMIT p_limit;
END;
$$;

-- Global invoice listing (accountant dashboard)
CREATE OR REPLACE FUNCTION fn_list_all_invoices(
    p_cursor UUID    DEFAULT NULL,
    p_limit  INT     DEFAULT 20,
    p_status VARCHAR DEFAULT NULL
)
RETURNS TABLE (
    public_id         UUID,
    student_uuid      UUID,
    student_name      VARCHAR(255),
    total_amount      DECIMAL(12,2),
    discount_amount   DECIMAL(12,2),
    net_amount        DECIMAL(12,2),
    status            VARCHAR(20),
    academic_year     VARCHAR(20),
    created_at        TIMESTAMPTZ,
    updated_at        TIMESTAMPTZ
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
    WHERE
        (p_cursor IS NULL OR i.public_id > p_cursor)
        AND (p_status IS NULL OR i.status = p_status::VARCHAR(20))
    ORDER BY i.public_id ASC
    LIMIT p_limit;
END;
$$;

COMMIT;
