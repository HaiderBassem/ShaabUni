-- ========================================================
-- Migration 000005: Authentication Functions
-- Login flow: fetch user by username with roles
-- ========================================================
BEGIN;

-- ---------------------------------------------------------
-- fn_get_user_by_username
--
-- Fetches a user's full authentication profile by username.
-- Returns exactly ONE row containing:
--   - User identity fields (public_id, username, password_hash)
--   - Linked employee/student UUID (if any)
--   - Active status
--   - Aggregated role names as a TEXT[] array
--
-- This function is the backbone of the login flow.
-- The service layer uses the returned password_hash for
-- bcrypt comparison, and the roles array for JWT claims.
--
-- Raises P0002 if no user matches the given username.
-- ---------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_get_user_by_username(p_username VARCHAR)
RETURNS TABLE(
    out_id          UUID,
    out_username    VARCHAR,
    out_password    VARCHAR,
    out_emp_id      UUID,
    out_stu_id      UUID,
    out_active      BOOLEAN,
    out_roles       TEXT[]
)
LANGUAGE plpgsql STABLE
AS $$
BEGIN
    RETURN QUERY
    SELECT
        u.public_id,
        u.username,
        u.password_hash,
        e.public_id     AS emp_uuid,
        s.public_id     AS stu_uuid,
        u.is_active,
        COALESCE(
            ARRAY_AGG(r.name) FILTER (WHERE r.name IS NOT NULL),
            '{}'::TEXT[]
        ) AS roles
    FROM users u
    LEFT JOIN employees e  ON e.id = u.employee_id
    LEFT JOIN students s   ON s.id = u.student_id
    LEFT JOIN user_roles ur ON ur.user_id = u.id
    LEFT JOIN roles r       ON r.id = ur.role_id
    WHERE u.username = p_username
    GROUP BY u.id, u.public_id, u.username, u.password_hash,
             e.public_id, s.public_id, u.is_active;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'User not found: %', p_username
            USING ERRCODE = 'P0002';
    END IF;
END;
$$;

COMMIT;
