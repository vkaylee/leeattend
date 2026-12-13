import { render, screen } from "@testing-library/react";

import { describe, expect, it, vi } from "vitest";

import type { Shift, WorkingPatternDetail } from "@/lib/api/types";

import { PatternPopoverDetails } from "../pattern-popover-details";

vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (key: string) => key }) }));

const detail: WorkingPatternDetail = { id: "detail", pattern_id: "pattern", schedule_day: 1, shift_id: "shift" };
const baseShift = { id: "shift", name: "Day", is_active: true, created_at: "", updated_at: "" };

describe("PatternPopoverDetails", () => {
  it("shows a placeholder when the API omits intervals", () => {
    render(<PatternPopoverDetails dayDetails={[detail]} dayName="Monday" shifts={[baseShift as Shift]} />);
    expect(screen.getByText("-- - --")).toBeInTheDocument();
    expect(screen.queryByText(/shifts.table.break_time/)).not.toBeInTheDocument();
  });

  it("shows the interval and break when both break times exist", () => {
    const shift = { ...baseShift, intervals: [{ start_time: "08:00:00", end_time: "17:00:00", break_start: "12:00:00", break_end: "13:00:00", break_duration_minutes: 60 }] } as Shift;
    render(<PatternPopoverDetails dayDetails={[detail]} dayName="Monday" shifts={[shift]} />);
    expect(screen.getByText("08:00 - 17:00")).toBeInTheDocument();
    expect(screen.getByText("shifts.table.break_time: 12:00 - 13:00 (60m)")).toBeInTheDocument();
  });
});
