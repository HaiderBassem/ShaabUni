-- ========================================================
-- Migration 000001: Rollback — Drop Everything
-- ========================================================

BEGIN;

-- Drop triggers first
DROP TRIGGER IF EXISTS trg_invoices_updated ON student_invoices;
DROP TRIGGER IF EXISTS trg_users_updated ON users;
DROP TRIGGER IF EXISTS trg_students_updated ON students;
DROP TRIGGER IF EXISTS trg_employees_updated ON employees;
DROP TRIGGER IF EXISTS trg_departments_updated ON departments;

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS student_invoices;
DROP TABLE IF EXISTS tuitions;
DROP TABLE IF EXISTS discount_allocations;
DROP TABLE IF EXISTS discounts;
DROP TABLE IF EXISTS student_grades;
DROP TABLE IF EXISTS subjects;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS students;
DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS batches;
DROP TABLE IF EXISTS departments;

-- Drop functions
DROP FUNCTION IF EXISTS update_timestamp();
DROP FUNCTION IF EXISTS uuid_generate_v7();

COMMIT;
