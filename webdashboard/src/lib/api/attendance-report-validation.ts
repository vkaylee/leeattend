import { ApiError } from "./errors";

export function validateDailyEmploymentIds(response: unknown): void {
  const rows: unknown = Array.isArray(response)
    ? response
    : (response as { data?: unknown } | null)?.data;
  if (!Array.isArray(rows)) return;
  for (const row of rows) {
    if (typeof row !== "object" || row === null || typeof (row as { employment_id?: unknown }).employment_id !== "string") {
      throw new ApiError(502, "Invalid daily attendance report: missing employment_id");
    }
  }
}
