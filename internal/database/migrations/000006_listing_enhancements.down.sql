BEGIN;

DROP FUNCTION IF EXISTS fn_list_all_invoices(UUID, INT, VARCHAR);

DROP FUNCTION IF EXISTS fn_list_students(UUID, INT, UUID, UUID, VARCHAR, VARCHAR, INT);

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
        (p_cursor IS NULL OR s.public_id > p_cursor)
        AND (p_department_uuid IS NULL OR d.public_id = p_department_uuid)
        AND (p_batch_uuid IS NULL OR b.public_id = p_batch_uuid)
        AND (p_status IS NULL OR s.status = p_status::VARCHAR(20))
    ORDER BY s.public_id ASC
    LIMIT p_limit;
END;
$$;

COMMIT;
