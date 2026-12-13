import { beforeEach, describe, expect, it, vi } from "vitest";

import { fetchEmployeeRelationships } from "../employees";
import { apiFetch } from "../helpers";

vi.mock("../helpers", () => ({ apiFetch: vi.fn() }));

describe("fetchEmployeeRelationships", () => {
  beforeEach(() => vi.resetAllMocks());

  it("returns relationships from the paginated API response", async () => {
    const relationship = {
      employee_id: "employee-1", employer_id: "employer-1", end_date: null,
      id: "relationship-1", start_date: "2026-01-01", status: "active", tenure_id: "tenure-1",
    };
    vi.mocked(apiFetch).mockResolvedValueOnce(new Response(JSON.stringify({
      data: [relationship], total: 1, page: 1, limit: 50,
    }), { headers: { "Content-Type": "application/json" } }));

    await expect(fetchEmployeeRelationships("employee-1")).resolves.toEqual([relationship]);
    expect(apiFetch).toHaveBeenCalledWith("/api/v1/employees/employee-1/employment-relationships", { method: "GET" });
  });

  it("returns an empty list when the response contains no relationships", async () => {
    vi.mocked(apiFetch).mockResolvedValueOnce(new Response(JSON.stringify({
      data: [], total: 0, page: 1, limit: 50,
    }), { headers: { "Content-Type": "application/json" } }));

    await expect(fetchEmployeeRelationships("employee-1")).resolves.toEqual([]);
  });
});
