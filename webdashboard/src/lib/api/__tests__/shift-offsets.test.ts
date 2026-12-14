import { describe, expect, it, vi } from "vitest";

import { apiFetch } from "../helpers";
import { fetchShifts } from "../shifts";

vi.mock("../helpers", () => ({ apiFetch: vi.fn(), TIMEOUT: 30000 }));

describe("fetchShifts", () => {
  it("normalizes missing interval day offsets without changing explicit zeroes", async () => {
    vi.mocked(apiFetch).mockResolvedValueOnce(new Response(JSON.stringify({ data: [{
      id: "shift-1", intervals: [
        { start_time: "22:00", end_time: "06:00" },
        { start_time: "22:00", end_time: "06:00", start_day_offset: 0, end_day_offset: 0 },
        { start_time: "08:00", end_time: "17:00", start_day_offset: null, end_day_offset: null },
      ],
    }] }), { headers: { "Content-Type": "application/json" } }));
    const shifts = await fetchShifts();
    expect(shifts[0].intervals?.map(({ start_day_offset, end_day_offset }) => [start_day_offset, end_day_offset])).toEqual([[0, 1], [0, 0], [0, 0]]);
  });
});
