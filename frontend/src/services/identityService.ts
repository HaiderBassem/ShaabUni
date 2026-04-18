import apiClient from "@/api/axios";
import { unwrapData } from "@/api/envelope";

export interface HireEmployeeRequest {
  department_id: string;
  full_name: string;
  job_title: string;
  username: string;
  password: string;
  role_id: string;
}

export interface HireEmployeeResult {
  employee_id: string;
  user_id: string;
  message: string;
}

export async function hireEmployee(
  body: HireEmployeeRequest
): Promise<HireEmployeeResult> {
  const res = await apiClient.post<unknown>("/employees/hire", body);
  return unwrapData<HireEmployeeResult>(res);
}
