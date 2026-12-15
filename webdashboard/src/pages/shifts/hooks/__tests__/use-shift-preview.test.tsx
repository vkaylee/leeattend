import type { ReactNode } from "react";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";

import { afterEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/lib/api/errors";
import { previewShift } from "@/lib/api/shifts";

import { useShiftPreview } from "../use-shift-preview";

vi.mock("@/lib/api/shifts", () => ({ previewShift: vi.fn() }));

const interval = {
  breakDuration: 60, breakEnd: "", breakPunchMode: "none" as const,
  breakStart: "", endDayOffset: 0, endTime: "17:00", intervalName: "",
  isFixedBreak: false, isNightShift: false, key: "first", startDayOffset: 0, startTime: "08:00",
};
const response = {
  expected_punches: 4, total_duration_minutes: 540,
  total_break_minutes: null, total_work_minutes: null,
  intervals: [{ duration_minutes: 540, break_minutes: null, work_minutes: null, expected_punches: 4, break_label: "actual" as const }],
};

function wrapper({ children }: { children: ReactNode }) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

afterEach(() => { vi.clearAllMocks(); });

describe("useShiftPreview", () => {
  it("debounces rapid drafts and preserves explicit day offsets in the request", async () => {
    vi.mocked(previewShift).mockResolvedValue(response);
    const { result, rerender } = renderHook(({ value }) => useShiftPreview([value]), { wrapper, initialProps: { value: interval } });
    rerender({ value: { ...interval, startTime: "22:00", endTime: "06:00", endDayOffset: 1 } });
    expect(previewShift).not.toHaveBeenCalled();
    await waitFor(() => { expect(result.current.status).toBe("success"); });
    expect(previewShift).toHaveBeenCalledTimes(1);
    expect(previewShift).toHaveBeenCalledWith({ intervals: [expect.objectContaining({
      start_time: "22:00:00", end_time: "06:00:00", start_day_offset: 0, end_day_offset: 1,
      break_start: null, break_end: null, break_punch_mode: "none",
    })] }, expect.any(AbortSignal));
    expect(result.current.data).toEqual(response);
  });

  it("clears old results immediately and ignores a superseded response", async () => {
    let resolveOld!: (value: typeof response) => void;
    vi.mocked(previewShift).mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve; }));
    vi.mocked(previewShift).mockResolvedValue(response);
    const { result, rerender } = renderHook(({ value }) => useShiftPreview([value]), { wrapper, initialProps: { value: interval } });
    await waitFor(() => { expect(previewShift).toHaveBeenCalledTimes(1); });
    const signal = vi.mocked(previewShift).mock.calls[0][1]!;
    rerender({ value: { ...interval, breakDuration: 30 } });
    expect(result.current.data).toBeUndefined();
    expect(signal.aborted).toBe(true);
    await waitFor(() => { expect(result.current.status).toBe("success"); });
    await act(async () => { resolveOld({ ...response, expected_punches: 99 }); });
    expect(result.current.data?.expected_punches).toBe(4);
  });

  it("does not request incomplete drafts or keep results for them", async () => {
    vi.mocked(previewShift).mockResolvedValue(response);
    const { result, rerender } = renderHook(({ value }) => useShiftPreview([value]), { wrapper, initialProps: { value: interval } });
    await waitFor(() => { expect(result.current.status).toBe("success"); });
    rerender({ value: { ...interval, startTime: "" } });
    expect(result.current.status).toBe("incomplete");
    expect(result.current.data).toBeUndefined();
    expect(previewShift).toHaveBeenCalledTimes(1);
  });

  it("distinguishes invalid drafts from service failures", async () => {
    vi.mocked(previewShift).mockRejectedValue(new ApiError(400, "Bad Request", "VALIDATION_ERROR"));
    const { result } = renderHook(() => useShiftPreview([interval]), { wrapper });
    await waitFor(() => { expect(result.current.status).toBe("invalid"); });
    expect(result.current.data).toBeUndefined();
  });

  it("exposes failure and retry without falling back to frontend arithmetic", async () => {
    vi.mocked(previewShift).mockRejectedValueOnce(new TypeError("Network unavailable")).mockResolvedValue(response);
    const { result } = renderHook(() => useShiftPreview([interval]), { wrapper });
    await waitFor(() => { expect(result.current.status).toBe("error"); });
    expect(result.current.data).toBeUndefined();
    act(() => { result.current.retry(); });
    await waitFor(() => { expect(result.current.status).toBe("success"); });
  });
});
