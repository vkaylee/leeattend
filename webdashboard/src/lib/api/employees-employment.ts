import type { components } from "@/types/api-generated";

import type { Employment, PaginatedResponse } from "./types";

import { client } from "./client";

export interface EmploymentRelationshipRecord {
  employee_id: string;
  employer_id: string;
  end_date?: string | null;
  id: string;
  start_date: string;
  status: string;
  tenure_id: string;
}

export async function fetchEmployeeRelationships(
  employeeId: string,
): Promise<EmploymentRelationshipRecord[]> {
  const { data } = await client.GET<PaginatedResponse<EmploymentRelationshipRecord>>(
    "/api/v1/employees/{id}/employment-relationships",
    { params: { path: { id: employeeId } } },
  );
  return data.data;
}

export async function fetchEmployeeEmployments(
  employeeId: string,
): Promise<Employment[]> {
  const { data } = await client.GET<Employment[]>("/api/v1/employees/{employee_id}/employments", {
    params: {
      path: { employee_id: employeeId },
    },
  });
  return data;
}

export type UpdateEmploymentRequest = components["schemas"]["UpdateEmploymentRequest"];

export async function updateEmployeeEmployment(
  employeeId: string,
  employmentId: string,
  body: UpdateEmploymentRequest,
): Promise<Employment> {
  const { data } = await client.PATCH<Employment>("/api/v1/employees/{employee_id}/employments/{employment_id}", {
    params: {
      path: { employee_id: employeeId, employment_id: employmentId },
    },
    body,
  });
  return data;
}
