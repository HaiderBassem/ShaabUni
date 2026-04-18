-- ========================================================
-- Migration 000005: Rollback — Drop Authentication Functions
-- ========================================================
BEGIN;

DROP FUNCTION IF EXISTS fn_get_user_by_username(VARCHAR);

COMMIT;
