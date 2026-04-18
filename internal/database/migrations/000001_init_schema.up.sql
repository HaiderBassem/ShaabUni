-- ========================================================
-- Migration 000001: Initial Schema
-- ShaabUni — University Management System
-- PostgreSQL 13+
-- ========================================================

BEGIN;

-- ========================================================
-- 0. Utility Functions
-- ========================================================

-- UUID v7: time-ordered (48-bit ms timestamp + random)
-- Better index performance than v4 due to sequential ordering
CREATE OR REPLACE FUNCTION uuid_generate_v7()
RETURNS UUID AS $$
DECLARE
    unix_ts_ms BIGINT;
    uuid_bytes BYTEA;
BEGIN
    unix_ts_ms = (extract(epoch from clock_timestamp()) * 1000)::BIGINT;
    uuid_bytes = substring(int8send(unix_ts_ms) from 3);  -- 6 bytes: timestamp
    uuid_bytes = uuid_bytes || gen_random_bytes(10);       -- 10 bytes: random

    -- Set version to 7 (0111xxxx in byte 7)
    uuid_bytes = set_byte(uuid_bytes, 6, (get_byte(uuid_bytes, 6) & 15) | 112);
    -- Set variant to 2 (10xxxxxx in byte 9)
    uuid_bytes = set_byte(uuid_bytes, 8, (get_byte(uuid_bytes, 8) & 63) | 128);

    RETURN encode(uuid_bytes, 'hex')::UUID;
END;
$$ LANGUAGE plpgsql VOLATILE;

CREATE OR REPLACE FUNCTION update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ========================================================
-- 1. الهيكلية الإدارية والأكاديمية
-- ========================================================

CREATE TABLE departments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    name VARCHAR(150) NOT NULL,
    total_stages INT NOT NULL DEFAULT 4,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE batches (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    enrollment_year INT NOT NULL UNIQUE,
    description VARCHAR(255)
);

CREATE TABLE employees (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    department_id BIGINT REFERENCES departments(id) ON DELETE SET NULL,
    full_name VARCHAR(255) NOT NULL,
    job_title VARCHAR(100) NOT NULL,
    hire_date DATE NOT NULL DEFAULT CURRENT_DATE,
    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'suspended')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE students (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    department_id BIGINT REFERENCES departments(id) ON DELETE RESTRICT,
    batch_id BIGINT REFERENCES batches(id) ON DELETE RESTRICT,
    full_name VARCHAR(255) NOT NULL,
    current_stage INT NOT NULL DEFAULT 1,
    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'suspended', 'graduated')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ========================================================
-- 2. نظام الحسابات والصلاحيات (RBAC)
-- ========================================================

CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    employee_id BIGINT REFERENCES employees(id) ON DELETE CASCADE,
    student_id BIGINT REFERENCES students(id) ON DELETE CASCADE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_user_identity CHECK (
        (employee_id IS NOT NULL)::INT + (student_id IS NOT NULL)::INT = 1
    )
);

CREATE TABLE roles (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(255)
);

CREATE TABLE permissions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    description VARCHAR(255)
);

CREATE TABLE role_permissions (
    role_id BIGINT REFERENCES roles(id) ON DELETE CASCADE,
    permission_id BIGINT REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE user_roles (
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    role_id BIGINT REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

-- ========================================================
-- 3. المناهج والدرجات
-- ========================================================

CREATE TABLE subjects (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    department_id BIGINT REFERENCES departments(id) ON DELETE CASCADE,
    batch_id BIGINT REFERENCES batches(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50),
    stage_number INT NOT NULL,
    semester INT NOT NULL DEFAULT 1,
    units INT NOT NULL DEFAULT 3,
    UNIQUE(department_id, batch_id, stage_number, code)
);

CREATE TABLE student_grades (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    student_id BIGINT REFERENCES students(id) ON DELETE CASCADE,
    subject_id BIGINT REFERENCES subjects(id) ON DELETE CASCADE,
    midterm_score DECIMAL(5, 2) NOT NULL DEFAULT 0,
    final_score DECIMAL(5, 2) NOT NULL DEFAULT 0,
    total_score DECIMAL(5, 2) GENERATED ALWAYS AS (midterm_score + final_score) STORED,
    is_passed BOOLEAN GENERATED ALWAYS AS ((midterm_score + final_score) >= 50) STORED,
    academic_year VARCHAR(20) NOT NULL,
    UNIQUE(student_id, subject_id, academic_year)
);

-- ========================================================
-- 4. النظام المالي (أقساط وخصومات)
-- ========================================================

CREATE TABLE discounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    name VARCHAR(100) NOT NULL,
    discount_type VARCHAR(20) NOT NULL
        CHECK (discount_type IN ('percentage', 'fixed_amount')),
    value DECIMAL(12, 2) NOT NULL
);

CREATE TABLE discount_allocations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    discount_id BIGINT REFERENCES discounts(id) ON DELETE CASCADE,
    target_student_id BIGINT REFERENCES students(id) ON DELETE CASCADE,
    target_department_id BIGINT REFERENCES departments(id) ON DELETE CASCADE,
    target_batch_id BIGINT REFERENCES batches(id) ON DELETE CASCADE,
    CONSTRAINT chk_single_target CHECK (
        (target_student_id IS NOT NULL)::INT +
        (target_department_id IS NOT NULL)::INT +
        (target_batch_id IS NOT NULL)::INT = 1
    )
);

CREATE TABLE tuitions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    department_id BIGINT REFERENCES departments(id) ON DELETE CASCADE,
    stage_number INT NOT NULL,
    base_amount DECIMAL(12, 2) NOT NULL,
    academic_year VARCHAR(20) NOT NULL,
    UNIQUE(department_id, stage_number, academic_year)
);

CREATE TABLE student_invoices (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    student_id BIGINT REFERENCES students(id) ON DELETE CASCADE,
    total_amount DECIMAL(12, 2) NOT NULL,
    discount_amount DECIMAL(12, 2) NOT NULL DEFAULT 0,
    net_amount DECIMAL(12, 2) GENERATED ALWAYS AS (total_amount - discount_amount) STORED,
    status VARCHAR(20) NOT NULL DEFAULT 'unpaid'
        CHECK (status IN ('unpaid', 'partial', 'paid', 'overdue', 'cancelled')),
    academic_year VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE payments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    invoice_id BIGINT REFERENCES student_invoices(id) ON DELETE CASCADE,
    amount_paid DECIMAL(12, 2) NOT NULL,
    payment_method VARCHAR(30) NOT NULL DEFAULT 'cash'
        CHECK (payment_method IN ('cash', 'bank_transfer', 'online', 'check')),
    receipt_number VARCHAR(100) UNIQUE NOT NULL,
    payment_date TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ========================================================
-- 5. سجل الحركات (Audit Logs)
-- ========================================================

CREATE TABLE audit_logs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    table_name VARCHAR(100) NOT NULL,
    record_id BIGINT NOT NULL,
    action VARCHAR(10) NOT NULL
        CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    old_data JSONB,
    new_data JSONB,
    changed_by BIGINT REFERENCES users(id),
    ip_address VARCHAR(45),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ========================================================
-- 6. الفهارس (Indexes)
-- ========================================================

-- Employees
CREATE INDEX idx_employees_department ON employees(department_id);
CREATE INDEX idx_employees_status ON employees(status);

-- Students
CREATE INDEX idx_students_department ON students(department_id);
CREATE INDEX idx_students_batch ON students(batch_id);
CREATE INDEX idx_students_status ON students(status);

-- Users
CREATE INDEX idx_users_employee ON users(employee_id);
CREATE INDEX idx_users_student ON users(student_id);

-- Subjects
CREATE INDEX idx_subjects_department ON subjects(department_id);
CREATE INDEX idx_subjects_batch ON subjects(batch_id);
CREATE INDEX idx_subjects_stage_semester ON subjects(stage_number, semester);

-- Grades
CREATE INDEX idx_grades_student ON student_grades(student_id);
CREATE INDEX idx_grades_subject ON student_grades(subject_id);

-- Financial
CREATE INDEX idx_invoices_student ON student_invoices(student_id);
CREATE INDEX idx_invoices_status ON student_invoices(status);
CREATE INDEX idx_payments_invoice ON payments(invoice_id);
CREATE INDEX idx_discount_alloc_discount ON discount_allocations(discount_id);

-- Audit Logs
CREATE INDEX idx_audit_table_record ON audit_logs(table_name, record_id);
CREATE INDEX idx_audit_created ON audit_logs(created_at);
CREATE INDEX idx_audit_changed_by ON audit_logs(changed_by);

-- ========================================================
-- 7. Triggers — تحديث updated_at تلقائياً
-- ========================================================

CREATE TRIGGER trg_departments_updated
    BEFORE UPDATE ON departments
    FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_employees_updated
    BEFORE UPDATE ON employees
    FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_students_updated
    BEFORE UPDATE ON students
    FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_users_updated
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trg_invoices_updated
    BEFORE UPDATE ON student_invoices
    FOR EACH ROW EXECUTE FUNCTION update_timestamp();

COMMIT;
