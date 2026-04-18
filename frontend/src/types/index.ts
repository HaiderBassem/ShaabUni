// =============================================================================
// ShaabUni — TypeScript Interfaces
// Mirrors the Go backend domain structs for type-safe API communication.
// =============================================================================

import type { LucideIcon } from "lucide-react";

/** User represents a login account returned by the backend. */
export interface User {
  id: string;
  username: string;
  employee_id?: string | null;
  student_id?: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

/** AuthUser is the decoded user info stored in the frontend auth context. */
export interface AuthUser {
  user_id: string;
  username: string;
  roles: string[];
  employee_id?: string | null;
  student_id?: string | null;
}

/** LoginRequest is the payload sent to POST /api/v1/login. */
export interface LoginRequest {
  username: string;
  password: string;
}

/**
 * LoginResponse matches the Go backend's AuthResult struct.
 * Returned by POST /api/v1/login on success.
 */
export interface LoginResponse {
  token: string;
  user_id: string;
  username: string;
  roles: string[];
  employee_id?: string | null;
  student_id?: string | null;
  expires_at: string;
}

/** APIResponse wraps all backend responses in a consistent envelope. */
export interface APIResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
}

// =============================================================================
// Student Domain
// =============================================================================

/** Student mirrors the Go domain.Student struct. */
export interface Student {
  id: string;
  department_id: string;
  department_name: string;
  batch_id: string;
  batch_year: number;
  full_name: string;
  current_stage: number;
  status: "active" | "inactive" | "suspended" | "graduated";
  created_at: string;
  updated_at: string;
}

/** CreateStudentDTO mirrors the Go domain.CreateStudentDTO. */
export interface CreateStudentDTO {
  department_id: string;
  batch_id: string;
  full_name: string;
  current_stage?: number;
}

/** UpdateStudentDTO mirrors the Go domain.UpdateStudentDTO. */
export interface UpdateStudentDTO {
  full_name?: string;
  current_stage?: number;
  status?: "active" | "inactive" | "suspended" | "graduated";
  department_id?: string;
  batch_id?: string;
}

/** StudentFilter mirrors the Go domain.StudentFilter. */
export interface StudentFilter {
  cursor?: string;
  page_size?: number;
  department_id?: string;
  batch_id?: string;
  status?: string;
  /** Partial case-insensitive match on full name (server-side). */
  name_search?: string;
  /** Filter by current academic stage. */
  stage?: number;
}

/** PageResult is a generic cursor-paginated response. */
export interface PageResult<T> {
  items: T[];
  next_cursor?: string | null;
  has_more: boolean;
}

// =============================================================================
// Employee & Identity
// =============================================================================

/** Employee mirrors the Go domain.Employee struct. */
export interface Employee {
  id: string;
  department_id: string;
  department_name: string;
  full_name: string;
  job_title: string;
  hire_date: string;
  status: string;
  created_at: string;
  updated_at: string;
}

// =============================================================================
// Academic Domain
// =============================================================================

/** Subject mirrors the Go domain.Subject struct. */
export interface Subject {
  id: string;
  department_id: string;
  department_name: string;
  batch_id: string;
  batch_year: number;
  name: string;
  code: string;
  stage_number: number;
  semester: number;
  units: number;
}

/** Grade mirrors the Go domain.Grade struct. */
export interface Grade {
  id: string;
  student_id: string;
  student_name: string;
  subject_id: string;
  subject_name: string;
  midterm_score: string;
  final_score: string;
  total_score: string;
  is_passed: boolean;
  academic_year: string;
}

/** SubmitGradeDTO mirrors the Go handler's submitGradeRequest. */
export interface SubmitGradeRequest {
  student_id: string;
  subject_id: string;
  midterm_score: string;
  final_score: string;
  academic_year: string;
}

// =============================================================================
// Financial Domain
// =============================================================================

/** Invoice mirrors the Go domain.Invoice struct. */
export interface Invoice {
  id: string;
  student_id: string;
  student_name: string;
  total_amount: string;
  discount_amount: string;
  net_amount: string;
  status: "unpaid" | "partial" | "paid" | "overdue" | "cancelled";
  academic_year: string;
  created_at: string;
  updated_at: string;
}

/** ProcessPaymentRequest mirrors the Go handler's processPaymentRequest. */
export interface ProcessPaymentRequest {
  invoice_id: string;
  amount: string;
  receipt_number: string;
  payment_method: "cash" | "bank_transfer" | "online" | "check";
}

/** Discount mirrors the Go domain.Discount struct. */
export interface Discount {
  id: string;
  name: string;
  discount_type: "percentage" | "fixed_amount";
  value: string;
}

// =============================================================================
// Enrollment
// =============================================================================

/** EnrollRequest mirrors the Go handler's enrollRequest. */
export interface EnrollRequest {
  department_id: string;
  batch_id: string;
  full_name: string;
  current_stage?: number;
  tuition_amount: string;
  academic_year: string;
  discount_id?: string | null;
}

/** EnrollResponse mirrors the Go handler's enrollResponse. */
export interface EnrollResponse {
  student_id: string;
  invoice_id: string;
  message: string;
}

// =============================================================================
// Lookup / Reference Data
// =============================================================================

/** Department is a lightweight lookup used in dropdowns. */
export interface Department {
  id: string;
  name: string;
  total_stages?: number;
}

/** Batch is a lightweight lookup used in dropdowns. */
export interface Batch {
  id: string;
  year: number;
}

// =============================================================================
// Navigation
// =============================================================================

/** NavItem defines a sidebar navigation entry. */
export interface NavItem {
  label: string;
  path: string;
  icon: LucideIcon;
  roles?: string[];
}
