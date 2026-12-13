import { act, renderHook } from "@testing-library/react";

import { beforeEach, describe, expect, it, vi } from "vitest";

import { exportAttendanceReport } from "@/lib/api/attendance-monitoring";
import { downloadBlob } from "@/lib/api/download-helper";

import { useExportDialog } from "../hooks/use-export-dialog";

vi.mock("@/lib/api/attendance-monitoring", () => ({
  exportAttendanceReport: vi.fn(),
}));
vi.mock("@/lib/api/download-helper", () => ({ downloadBlob: vi.fn() }));

describe("useExportDialog", () => {
  const onClose = vi.fn();
  const options = {
    isOpen: true,
    onClose,
    startDate: "2024-01-01",
    endDate: "2024-01-31",
    reportType: "summary" as const,
  };

  beforeEach(() => {
    vi.resetAllMocks();
  });

  it("clears a failure when the dialog closes and reopens", async () => {
    vi.mocked(exportAttendanceReport).mockRejectedValueOnce(new Error("Server error"));
    const { result, rerender } = renderHook(useExportDialog, { initialProps: options });

    await act(async () => { await result.current.handleStartExport(); });
    expect(result.current.phase).toBe("failed");
    expect(result.current.error).toBe("Server error");
    rerender({ ...options, isOpen: false });
    expect(result.current.phase).toBe("failed");
    rerender(options);
    expect(result.current.phase).toBe("idle");
    expect(result.current.error).toBeNull();
  });

  it("clears the error on retry and downloads the successful response", async () => {
    const blob = new Blob(["xlsx"]);
    let resolveExport: (value: Blob) => void = vi.fn();
    vi.mocked(exportAttendanceReport)
      .mockRejectedValueOnce(new Error("Server error"))
      .mockImplementationOnce(() => new Promise<Blob>((resolve) => { resolveExport = resolve; }));
    const { result } = renderHook(useExportDialog, { initialProps: options });

    await act(async () => { await result.current.handleStartExport(); });
    let retry: Promise<void> = Promise.resolve();
    act(() => { retry = result.current.handleStartExport(); });
    expect(result.current.phase).toBe("downloading");
    expect(result.current.error).toBeNull();
    await act(async () => { resolveExport(blob); await retry; });
    expect(exportAttendanceReport).toHaveBeenCalledTimes(2);
    expect(downloadBlob).toHaveBeenCalledWith(blob, "attendance-report-2024-01-01-to-2024-01-31.xlsx");
    expect(result.current.phase).toBe("completed");
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it.each(["resolve", "reject"] as const)("resets on reopen but still handles an in-flight %s", async (outcome) => {
    const blob = new Blob(["xlsx"]);
    let resolveExport: (value: Blob) => void = vi.fn();
    let rejectExport: (reason: Error) => void = vi.fn();
    vi.mocked(exportAttendanceReport).mockImplementationOnce(() => new Promise<Blob>((resolve, reject) => {
      resolveExport = resolve;
      rejectExport = reject;
    }));
    const { result, rerender } = renderHook(useExportDialog, { initialProps: options });
    let request: Promise<void> = Promise.resolve();
    act(() => { request = result.current.handleStartExport(); });
    expect(result.current.phase).toBe("downloading");
    rerender({ ...options, isOpen: false });
    expect(result.current.phase).toBe("downloading");
    rerender(options);
    expect(result.current.phase).toBe("idle");
    await act(async () => {
      if (outcome === "resolve") resolveExport(blob);
      else rejectExport(new Error("Late failure"));
      await request;
    });
    expect(result.current.phase).toBe(outcome === "resolve" ? "completed" : "failed");
    expect(result.current.error).toBe(outcome === "resolve" ? null : "Late failure");
    expect(downloadBlob).toHaveBeenCalledTimes(outcome === "resolve" ? 1 : 0);
    expect(onClose).toHaveBeenCalledTimes(outcome === "resolve" ? 1 : 0);
  });
});
