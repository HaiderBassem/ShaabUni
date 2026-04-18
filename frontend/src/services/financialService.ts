import apiClient from "@/api/axios";
import { unwrapData } from "@/api/envelope";
import type { Invoice, PageResult, ProcessPaymentRequest } from "@/types";

export interface InvoiceListFilter {
  cursor?: string;
  page_size?: number;
  status?: string;
}

function invoiceParams(f: InvoiceListFilter): string {
  const p = new URLSearchParams();
  if (f.cursor) p.set("cursor", f.cursor);
  if (f.page_size != null) p.set("page_size", String(f.page_size));
  if (f.status) p.set("status", f.status);
  return p.toString();
}

export async function listInvoices(
  filter: InvoiceListFilter
): Promise<PageResult<Invoice>> {
  const qs = invoiceParams(filter);
  const res = await apiClient.get<unknown>(`/invoices${qs ? `?${qs}` : ""}`);
  return unwrapData<PageResult<Invoice>>(res);
}

export interface RecordPaymentResult {
  payment_id: string;
  message: string;
}

export async function recordPayment(
  body: ProcessPaymentRequest
): Promise<RecordPaymentResult> {
  const res = await apiClient.post<unknown>("/payments", body);
  return unwrapData<RecordPaymentResult>(res);
}

export interface SetupTuitionRequest {
  department_id: string;
  stage_number: number;
  base_amount: string;
  academic_year: string;
}

export interface SetupTuitionResult {
  message: string;
}

export async function setupTuition(
  body: SetupTuitionRequest
): Promise<SetupTuitionResult> {
  const res = await apiClient.post<unknown>("/tuitions", body);
  return unwrapData<SetupTuitionResult>(res);
}

export interface CreateDiscountRequest {
  name: string;
  discount_type: "percentage" | "fixed_amount";
  value: string;
  target_type: "student" | "department" | "batch";
  target_id: string;
}

export interface CreateDiscountResult {
  discount_id: string;
  allocation_id: string;
  message: string;
}

export async function createDiscount(
  body: CreateDiscountRequest
): Promise<CreateDiscountResult> {
  const res = await apiClient.post<unknown>("/discounts", body);
  return unwrapData<CreateDiscountResult>(res);
}
