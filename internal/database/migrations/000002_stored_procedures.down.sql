-- ========================================================
-- Migration 000002: Rollback — Drop Stored Procedures
-- ========================================================

BEGIN;

-- Student functions
DROP FUNCTION IF EXISTS fn_create_student(UUID, UUID, VARCHAR, INT);
DROP FUNCTION IF EXISTS fn_get_student_by_uuid(UUID);
DROP FUNCTION IF EXISTS fn_list_students(UUID, INT, UUID, UUID, VARCHAR);
DROP FUNCTION IF EXISTS fn_update_student(UUID, VARCHAR, INT, VARCHAR, UUID, UUID);

-- Invoice & Financial functions
DROP FUNCTION IF EXISTS fn_create_invoice(UUID, DECIMAL, DECIMAL, VARCHAR);
DROP FUNCTION IF EXISTS fn_get_invoice_by_uuid(UUID);
DROP FUNCTION IF EXISTS fn_list_invoices_by_student(UUID, UUID, INT, VARCHAR);
DROP FUNCTION IF EXISTS fn_apply_discount_to_student(UUID, UUID);

COMMIT;
