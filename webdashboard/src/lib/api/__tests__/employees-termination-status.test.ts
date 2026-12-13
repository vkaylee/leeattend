import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../helpers", () => ({ apiFetch: vi.fn() }));

import { fetchTerminationJobStatus } from "../employees-termination";
import { apiFetch } from "../helpers";

describe("termination job committed result", () => {
  beforeEach(() => { vi.resetAllMocks(); });

  it("accepts committed counts only for matching completed job", async () => {
    vi.mocked(apiFetch).mockResolvedValue(new Response(JSON.stringify({ job_id: "job-1", status: "completed", result: { success_count: 2 } })));
    await expect(fetchTerminationJobStatus("job-1")).resolves.toMatchObject({ result: { success_count: 2 } });
  });

  it.each([
    [null, "Invalid import job response"],
    [{ job_id: "other", status: "completed", result: { success_count: 2 } }, "Invalid import job response"],
    [{ job_id: "job-1", status: "unknown", result: null }, "Invalid import job response"],
    [{ job_id: "job-1", status: "completed" }, "Invalid import job result"],
    [{ job_id: "job-1", status: "completed", result: [] }, "Invalid import job result"],
    [{ job_id: "job-1", status: "completed", result: { success_count: -1 } }, "Invalid import job result"],
    [{ job_id: "job-1", status: "completed", result: { success_count: 1.5 } }, "Invalid import job result"],
    [{ job_id: "job-1", status: "completed", result: null }, "Invalid import job completion"],
    [{ job_id: "job-1", status: "pending", result: { success_count: 2 } }, "Invalid import job completion"],
  ])("rejects invalid status/result %#", async (body, statusText) => {
    vi.mocked(apiFetch).mockResolvedValue(new Response(JSON.stringify(body)));
    await expect(fetchTerminationJobStatus("job-1")).rejects.toMatchObject({
      name: "ApiError", status: 502, statusText, message: `[502] ${statusText}`,
    });
  });

  it.each(["pending", "processing", "failed"])("accepts %s without result", async (status) => {
    const body = { job_id: "job-1", status, result: null };
    vi.mocked(apiFetch).mockResolvedValue(new Response(JSON.stringify(body)));
    await expect(fetchTerminationJobStatus("job-1")).resolves.toEqual(body);
  });

  it("preserves server error status and payload", async () => {
    vi.mocked(apiFetch).mockResolvedValue(new Response(JSON.stringify({ error: { code: "DENIED", message: "denied" } }), { status: 403, statusText: "Forbidden" }));
    await expect(fetchTerminationJobStatus("job-1")).rejects.toMatchObject({
      name: "ApiError", status: 403, statusText: "Forbidden", errorCode: "DENIED", errorBody: { error_code: "DENIED", message: "denied" },
    });
  });
});
