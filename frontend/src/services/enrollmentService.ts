import apiClient from "@/api/axios";
import { unwrapData } from "@/api/envelope";
import type { EnrollRequest, EnrollResponse } from "@/types";

/**
 * Registers a new student and creates the initial tuition invoice.
 */
export async function enrollNewStudent(
  payload: EnrollRequest
): Promise<EnrollResponse> {
  const res = await apiClient.post<unknown>("/enroll", payload);
  return unwrapData<EnrollResponse>(res);
}
