import { describe, expect, it, vi } from "vitest";

import { apiFetch } from "../helpers";
import { validateWorkPolicyVersion } from "../payroll-work-policies";

vi.mock("../helpers", () => ({ apiFetch: vi.fn() }));

describe("validateWorkPolicyVersion", () => {
  it("normalizes null or omitted issue lists", async () => {
    vi.mocked(apiFetch).mockResolvedValueOnce(new Response(JSON.stringify({
      version_id: "version-1", valid: true, blockers: null, checked_at: "2026-01-01",
    }), { headers: { "Content-Type": "application/json" } }));

    await expect(validateWorkPolicyVersion("group-1", "version-1")).resolves.toEqual({
      version_id: "version-1", valid: true, blockers: [], warnings: [], checked_at: "2026-01-01",
    });
  });
});
