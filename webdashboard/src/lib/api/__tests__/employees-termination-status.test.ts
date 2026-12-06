import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../helpers", () => ({ apiFetch: vi.fn() }));

import { fetchTerminationJobStatus } from "../employees-termination";
import { ApiError } from "../errors";
import { apiFetch } from "../helpers";

describe("termination job committed result", () => {
  beforeEach(() => { vi.resetAllMocks(); });

  it("accepts committed counts only for matching completed job", async () => {
    vi.mocked(apiFetch).mockResolvedValue(new Response(JSON.stringify({ job_id: "job-1", status: "completed", result: { success_count: 2 } })));
    await expect(fetchTerminationJobStatus("job-1")).resolves.toMatchObject({ result: { success_count: 2 } });
  });

  it.each([
    { job_id: "other", status: "completed", result: { success_count: 2 } },
    { job_id: "job-1", status: "completed", result: null },
    { job_id: "job-1", status: "pending", result: { success_count: 2 } },
    { job_id: "job-1", status: "completed", result: { success_count: -1 } },
    { job_id: "job-1", status: "unknown", result: null },
    { job_id: "job-1", status: "completed" },
  ])("rejects invalid status/result %#", async (body) => {
    vi.mocked(apiFetch).mockResolvedValue(new Response(JSON.stringify(body)));
    await expect(fetchTerminationJobStatus("job-1")).rejects.toBeInstanceOf(ApiError);
  });
});
