import apiClient from "@/api/axios";
import { unwrapData } from "@/api/envelope";
import type { PageResult, Student, StudentFilter } from "@/types";

function toSearchParams(filter: StudentFilter): string {
  const p = new URLSearchParams();
  if (filter.cursor) p.set("cursor", filter.cursor);
  if (filter.page_size != null) p.set("page_size", String(filter.page_size));
  if (filter.department_id) p.set("department_id", filter.department_id);
  if (filter.batch_id) p.set("batch_id", filter.batch_id);
  if (filter.status) p.set("status", filter.status);
  if (filter.name_search?.trim())
    p.set("name_search", filter.name_search.trim());
  if (filter.stage != null) p.set("stage", String(filter.stage));
  return p.toString();
}

/** Cursor-paginated student directory. */
export async function listStudents(
  filter: StudentFilter
): Promise<PageResult<Student>> {
  const qs = toSearchParams(filter);
  const res = await apiClient.get<unknown>(`/students${qs ? `?${qs}` : ""}`);
  return unwrapData<PageResult<Student>>(res);
}
