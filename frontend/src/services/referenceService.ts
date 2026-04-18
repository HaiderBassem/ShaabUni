import apiClient from "@/api/axios";
import { unwrapData } from "@/api/envelope";
import type { Batch, Department, Discount } from "@/types";

export async function listDepartments(): Promise<Department[]> {
  const res = await apiClient.get<unknown>("/departments");
  return unwrapData<Department[]>(res);
}

export async function listBatches(): Promise<Batch[]> {
  const res = await apiClient.get<unknown>("/batches");
  return unwrapData<Batch[]>(res);
}

export async function listDiscounts(): Promise<Discount[]> {
  const res = await apiClient.get<unknown>("/discounts");
  return unwrapData<Discount[]>(res);
}

export async function tuitionPreview(params: {
  department_id: string;
  stage: number;
  academic_year: string;
}): Promise<{ base_amount: string }> {
  const p = new URLSearchParams({
    department_id: params.department_id,
    stage: String(params.stage),
    academic_year: params.academic_year,
  });
  const res = await apiClient.get<unknown>(`/tuitions/preview?${p.toString()}`);
  return unwrapData<{ base_amount: string }>(res);
}
