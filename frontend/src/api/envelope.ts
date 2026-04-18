import type { AxiosResponse } from "axios";

/**
 * Unwraps the backend's standard `{ success, data }` JSON envelope.
 */
export function unwrapData<T>(response: AxiosResponse<unknown>): T {
  const body = response.data as { success?: boolean; data?: T };
  if (body && typeof body === "object" && body.data !== undefined) {
    return body.data as T;
  }
  return response.data as T;
}
