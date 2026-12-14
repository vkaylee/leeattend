import { describe, expect, it, vi } from "vitest";

vi.mock("../client", () => ({ client: { GET: vi.fn() } }));

import { fetchAttendanceReport } from "../attendance-reports";
import { client } from "../client";
import { fetchEmployees } from "../employees";

describe("required API response fields", () => {
  it.each([null, undefined])("rejects daily reports with %s employment ID", async (employment_id) => {
    vi.mocked(client.GET).mockResolvedValueOnce({ data: { data: [{ employment_id }] }, response: new Response() });
    await expect(fetchAttendanceReport({ start: "2026-01-01", end: "2026-01-02", type: "daily" })).rejects.toThrow("employment_id");
  });

  it.each([null, {}, { data: null }])("rejects malformed employee pages", async (data) => {
    vi.mocked(client.GET).mockResolvedValueOnce({ data, response: new Response() });
    await expect(fetchEmployees()).rejects.toThrow("employee");
  });
});
