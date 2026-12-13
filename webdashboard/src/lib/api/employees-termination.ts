import type { components } from "@/types/api-generated";

import { client } from "./client";
import { downloadBlob } from "./download-helper";
import { ApiError } from "./errors";
import { apiFetch } from "./helpers";

export type TerminationPreviewResponse = components["schemas"]["TerminationPreviewResponse"];
export type ConfirmTerminationRow = components["schemas"]["ConfirmTerminationRow"];

/** Upload Excel file to preview employee bulk terminations.
 *  Uses apiFetch directly because multipart/FormData is not modeled in the
 *  generated OpenAPI types. */
export async function uploadTerminationImportPreview(
  file: File,
): Promise<TerminationPreviewResponse> {
  const formData = new FormData();
  formData.append("file", file);
  const res = await apiFetch("/api/v1/employees/import-termination/preview", {
    method: "POST",
    body: formData,
  });
  if (!res.ok) await ApiError.rejectResponse(res);
  return res.json() as Promise<TerminationPreviewResponse>;
}

/** Confirm employee bulk terminations */
export async function confirmTerminationImport(
  rows: ConfirmTerminationRow[],
): Promise<{ success_count: number; job_id?: string }> {
  const { data } = await client.POST<{ success_count: number; job_id?: string }>(
    "/api/v1/employees/import-termination/confirm",
    {
      body: {
        rows,
      },
    },
  );
  return data;
}

export interface TerminationJobStatus {
  job_id: string;
  result: { success_count: number } | null;
  status: "pending" | "processing" | "completed" | "failed";
}

function validateTerminationJobResult(result: unknown): void {
  if (result === null) return;
  if (typeof result !== "object" || Array.isArray(result)) throw new ApiError(502, "Invalid import job result");
  const count = (result as Record<string, unknown>).success_count;
  if (typeof count !== "number" || !Number.isSafeInteger(count) || count < 0) throw new ApiError(502, "Invalid import job result");
}

export async function fetchTerminationJobStatus(jobId: string): Promise<TerminationJobStatus> {
  const res = await apiFetch(`/api/v1/employee-import-jobs/${encodeURIComponent(jobId)}`);
  if (!res.ok) await ApiError.rejectResponse(res);
  const body: unknown = await res.json();
  if (typeof body !== "object" || body === null) throw new ApiError(502, "Invalid import job response");
  const job = body as Record<string, unknown>;
  if (job.job_id !== jobId || !["pending", "processing", "completed", "failed"].includes(String(job.status))) {
    throw new ApiError(502, "Invalid import job response");
  }
  validateTerminationJobResult(job.result);
  if ((job.status === "completed") !== (job.result !== null)) throw new ApiError(502, "Invalid import job completion");
  return body as TerminationJobStatus;
}

/** Download bulk termination Excel template via authenticated fetch */
export async function downloadTerminationTemplate(lang = "en"): Promise<void> {
  const response = await apiFetch(`/api/v1/employees/import-termination/template?lang=${lang}`);
  if (!response.ok) throw new Error("Failed to download template");
  const filename = lang === "vi"
    ? "mau_import_nghi_viec.xlsx"
    : lang === "zh"
    ? "employee_termination_template_zh.xlsx"
    : "employee_termination_template.xlsx";
  downloadBlob(await response.blob(), filename);
}
