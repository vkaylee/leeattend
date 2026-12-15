import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import type { ReactElement } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { ShiftPreviewResponse } from "@/lib/api/shifts";

import { previewShift } from "@/lib/api/shifts";

import { ShiftTimelinePreview } from "../shift-timeline-preview";

vi.mock("@/lib/api/shifts", () => ({ previewShift: vi.fn() }));
vi.mock("react-i18next", () => ({
  useTranslation: () => ({ t: (key: string, fallback?: string) => fallback || key, i18n: { language: "en" } }),
}));

const interval = {
  intervalName: "Day Shift", startTime: "08:00", endTime: "17:00", startDayOffset: 0, endDayOffset: 0,
  breakDuration: 60, breakStart: "", breakEnd: "", breakPunchMode: "none" as const, isFixedBreak: false,
};
const response: ShiftPreviewResponse = {
  expected_punches: 2, total_duration_minutes: 540, total_break_minutes: 60, total_work_minutes: 480,
  intervals: [{ duration_minutes: 540, break_minutes: 60, work_minutes: 480, expected_punches: 2, break_label: "scheduled" }],
};
function renderPreview(ui: ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
  return render(ui, { wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider> });
}
function expectPunches(count: number) {
  const metric = screen.getByText("Lần chấm công dự kiến").parentElement;
  expect(metric).not.toBeNull();
  expect(within(metric!).getByText(String(count))).toBeDefined();
}
afterEach(() => { vi.clearAllMocks(); });

describe("ShiftTimelinePreview", () => {
  it("renders only backend metrics, including values not derived by the frontend", async () => {
    vi.mocked(previewShift).mockResolvedValue({ ...response, expected_punches: 7, total_work_minutes: 450 });
    renderPreview(<ShiftTimelinePreview intervals={[interval]} />);
    expect(screen.queryByText("Lần chấm công dự kiến")).toBeNull();
    await waitFor(() => { expectPunches(7); });
    expect(screen.getByText("7.50")).toBeDefined();
    expect(screen.getByText("9.0")).toBeDefined();
  });

  it("updates 2/4 punches for capture mode, without treating an allowed window as deduction", async () => {
    vi.mocked(previewShift).mockResolvedValue(response);
    const { rerender } = renderPreview(<ShiftTimelinePreview intervals={[interval]} />);
    await waitFor(() => { expectPunches(2); });
    const actual: ShiftPreviewResponse = {
      ...response, expected_punches: 4, total_break_minutes: null, total_work_minutes: null,
      intervals: [{ duration_minutes: 540, break_minutes: null, work_minutes: null, expected_punches: 4, break_label: "actual" }],
    };
    vi.mocked(previewShift).mockResolvedValue(actual);
    rerender(<ShiftTimelinePreview intervals={[{ ...interval, breakPunchMode: "required" }]} />);
    expect(screen.queryByText("Lần chấm công dự kiến")).toBeNull();
    await waitFor(() => { expectPunches(4); });
    expect(screen.getAllByText("—")).toHaveLength(2);
    expect(screen.getByText("shifts.modal.preview_actual_pending")).toBeDefined();
    rerender(<ShiftTimelinePreview intervals={[{ ...interval, breakPunchMode: "required", isFixedBreak: true, breakStart: "12:00", breakEnd: "13:00" }]} />);
    await waitFor(() => { expectPunches(4); });
    expect(screen.getAllByText("—")).toHaveLength(2);
    vi.mocked(previewShift).mockResolvedValue(response);
    rerender(<ShiftTimelinePreview intervals={[interval]} />);
    await waitFor(() => { expectPunches(2); });
  });

  it("shows retry after a failure, never locally computed numbers", async () => {
    vi.mocked(previewShift).mockRejectedValueOnce(new TypeError("Network unavailable")).mockResolvedValue(response);
    renderPreview(<ShiftTimelinePreview intervals={[interval]} />);
    await waitFor(() => { expect(screen.getByRole("alert").textContent).toContain("preview_error"); });
    expect(screen.queryByText("Lần chấm công dự kiến")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Thử lại" }));
    await waitFor(() => { expectPunches(2); });
  });

  it("handles incomplete and empty drafts without a preview request", () => {
    const { rerender } = renderPreview(<ShiftTimelinePreview intervals={[{ ...interval, startTime: "" }]} />);
    expect(screen.getByRole("status").textContent).toContain("preview_incomplete");
    rerender(<ShiftTimelinePreview intervals={[]} />);
    expect(previewShift).not.toHaveBeenCalled();
  });
});
