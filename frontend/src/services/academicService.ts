import apiClient from "@/api/axios";
import { unwrapData } from "@/api/envelope";
import type { Subject, SubmitGradeRequest } from "@/types";

export async function listSubjects(
  departmentId: string,
  stage: number
): Promise<Subject[]> {
  const p = new URLSearchParams({
    department_id: departmentId,
    stage: String(stage),
  });
  const res = await apiClient.get<unknown>(`/subjects?${p.toString()}`);
  return unwrapData<Subject[]>(res);
}

export interface SubmitGradeResult {
  grade_id: string;
  message: string;
}

export async function submitGrade(
  body: SubmitGradeRequest
): Promise<SubmitGradeResult> {
  const res = await apiClient.post<unknown>("/grades", body);
  return unwrapData<SubmitGradeResult>(res);
}

export interface CreateSubjectRequest {
  department_id: string;
  batch_id: string;
  name: string;
  code: string;
  stage_number: number;
  semester: number;
  units: number;
}

export interface CreateSubjectResult {
  subject_id: string;
  message: string;
}

export async function createSubject(
  body: CreateSubjectRequest
): Promise<CreateSubjectResult> {
  const res = await apiClient.post<unknown>("/subjects", body);
  return unwrapData<CreateSubjectResult>(res);
}

export interface PromoteStudentsRequest {
  department_id: string;
  batch_id: string;
  academic_year: string;
}

export interface PromoteStudentsResult {
  promoted_count: number;
  message: string;
}

export async function promoteStudents(
  body: PromoteStudentsRequest
): Promise<PromoteStudentsResult> {
  const res = await apiClient.post<unknown>("/promote", body);
  return unwrapData<PromoteStudentsResult>(res);
}
