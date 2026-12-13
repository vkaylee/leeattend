import * as reactQuery from "@tanstack/react-query";
import { render, screen, fireEvent, act, waitFor } from "@testing-library/react";

import { describe, expect, it, vi, beforeEach, afterEach } from "vitest";

import { createMockEmployee, createMockUseMyClockReturn, createMockUseMyProfile } from "@/__tests__/factories/test-factories";
import Button from "@/components/ui/button";
import * as toastHook from "@/components/ui/toast";
import * as essHooks from "@/hooks/use-ess";
import * as api from "@/lib/api";

import MyClockPage from "../my-clock-page";

// Mock hooks and libs
vi.mock("@/hooks/use-ess", () => ({
  useMyClock: vi.fn(),
  useMyProfile: vi.fn(),
}));

vi.mock("@/lib/api", () => ({
  fetchOrganization: vi.fn().mockResolvedValue({ date_format: "DD/MM/YYYY", timezone: "UTC", default_language: "en" }),
  fetchSchedules: vi.fn().mockResolvedValue([]),
  submitAttendanceAdjustment: vi.fn(),
}));

vi.mock("@/lib/datetime", () => ({
  toUTCISO: vi.fn((d, t) => `${d}T${t}Z`),
}));

vi.mock("@/components/ui/toast", () => ({
  useToast: vi.fn(),
}));

vi.mock("@tanstack/react-query", () => ({
  useQuery: vi.fn(),
}));

vi.mock("react-i18next", () => ({
  useTranslation: () => ({
    t: (key: string, defaultString?: string) => defaultString ?? key,
  }),
}));

vi.mock("../components/history-table", () => ({
  HistoryTable: () => <div data-testid="history-table" />
}));

vi.mock("../components/my-clock-skeleton", () => ({
  MyClockSkeleton: () => <div data-testid="my-clock-skeleton" />
}));

vi.mock("@/components/time-tracking/punch-card", () => ({
  PunchCard: ({ onPunch, onRequestAdjustment }: any) => (
    <div data-testid="punch-card">
      <Button data-testid="punch-btn" onClick={onPunch} variant="ghost">Punch</Button>
      <Button data-testid="adjust-btn" onClick={onRequestAdjustment} variant="ghost">Adjust</Button>
    </div>
  )
}));

vi.mock("@/components/time-tracking/adjustment-request-modal", () => ({
  AdjustmentRequestModal: ({ isOpen, onClose, onSubmit }: any) => (
    isOpen ? (
      <div data-testid="adjustment-modal">
        <Button data-testid="close-modal" onClick={onClose} variant="ghost">Close</Button>
        <Button data-testid="submit-modal" onClick={() => onSubmit({ date: "2026-05-01", punchTime: "08:00", reason: "Forgot" })} variant="ghost">Submit</Button>
      </div>
    ) : null
  )
}));

describe("MyClockPage", () => {
  const mockToast = {
    success: vi.fn(),
    error: vi.fn(),
  };

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(toastHook.useToast).mockReturnValue(mockToast as unknown as toastHook.ToastContextType);
    vi.mocked(reactQuery.useQuery).mockReturnValue({ data: { timezone: "UTC" } } as unknown as ReturnType<typeof reactQuery.useQuery>);
  });

  afterEach(() => { vi.useRealTimers(); });

  it("updates active elapsed time and rolls the schedule date at midnight", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-11-20T23:58:00Z"));
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile());
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ entries: [{ punch_in_time: "2026-11-20T23:00:00Z", punch_out_time: null }] as ReturnType<typeof createMockUseMyClockReturn>["entries"] }));
    render(<MyClockPage />);
    expect(screen.getByTestId("today-hours-summary")).toHaveTextContent("58p");
    act(() => { vi.advanceTimersByTime(60000); });
    expect(screen.getByTestId("today-hours-summary")).toHaveTextContent("59p");
    act(() => { vi.advanceTimersByTime(60000); });
    expect(vi.mocked(reactQuery.useQuery).mock.calls.some(([options]) => options.queryKey?.includes("2026-11-21"))).toBe(true);
  });

  it("renders loading state", () => {
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ isLoading: true }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ isLoading: false }));

    render(<MyClockPage />);
    expect(screen.getByTestId("my-clock-skeleton")).toBeInTheDocument();
  });

  it("renders empty state without profile", () => {
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ isLoading: false, employee: undefined }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ isLoading: false }));

    render(<MyClockPage />);
    expect(screen.getByText("common.no_profile")).toBeInTheDocument();
  });

  it("shows profile errors with retry instead of an empty profile", () => {
    const refetch = vi.fn().mockResolvedValue(undefined);
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ employee: undefined, isError: true, refetch }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn());
    render(<MyClockPage />);
    expect(screen.getByRole("alert")).toHaveTextContent("ess.clock.load_error");
    fireEvent.click(screen.getByRole("button", { name: "ess.clock.retry" }));
    expect(refetch).toHaveBeenCalledOnce();
  });

  it("shows no employment without enabling attendance queries", () => {
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ employee: createMockEmployee({ active_employment_id: undefined }) }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn());
    render(<MyClockPage />);
    expect(screen.getByRole("status")).toHaveTextContent("ess.clock.no_employment");
    expect(essHooks.useMyClock).toHaveBeenCalledWith({ enabled: false });
  });

  it("keeps attendance available while the schedule loads", () => {
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ employee: createMockEmployee() }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn());
    vi.mocked(reactQuery.useQuery).mockImplementation((opts: { queryKey?: readonly unknown[] }) =>
      (opts.queryKey?.[0] === "schedules" ? { isLoading: true } : { data: { timezone: "UTC" } }) as unknown as ReturnType<typeof reactQuery.useQuery>,
    );
    render(<MyClockPage />);
    expect(screen.getByTestId("my-clock-skeleton")).toBeInTheDocument();
    expect(screen.getByTestId("punch-card")).toBeInTheDocument();
  });

  it("shows schedule errors instead of missing schedule", () => {
    const refetch = vi.fn().mockResolvedValue(undefined);
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ employee: createMockEmployee() }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn());
    vi.mocked(reactQuery.useQuery).mockImplementation((opts: { queryKey?: readonly unknown[] }) =>
      (opts.queryKey?.[0] === "schedules" ? { isError: true, refetch } : { data: { timezone: "UTC" } }) as unknown as ReturnType<typeof reactQuery.useQuery>,
    );
    render(<MyClockPage />);
    fireEvent.click(screen.getByRole("button", { name: "ess.clock.retry" }));
    expect(refetch).toHaveBeenCalledOnce();
    expect(screen.getByTestId("punch-card")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("ess.clock.schedule_load_error");
  });

  it("renders content and handles punch successfully", async () => {
    const mockPunch = vi.fn().mockResolvedValue(true);
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ 
      isLoading: false, 
      employee: createMockEmployee({ id: "emp-1", full_name: "John Doe" }) 
    }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ 
      isLoading: false,
      submitAction: mockPunch,
      activeEntry: undefined,
      entries: [],
      isPunching: false,
    }));

    render(<MyClockPage />);
    
    expect(screen.getByTestId("punch-card")).toBeInTheDocument();
    
    act(() => {
      fireEvent.click(screen.getByTestId("punch-btn"));
    });

    await waitFor(() => { expect(mockPunch).toHaveBeenCalled(); });
    expect(mockToast.success).toHaveBeenCalledWith("Chấm công thành công");
  });

  it("handles punch error", async () => {
    const mockPunch = vi.fn().mockRejectedValue(new Error("Network Error"));
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ 
      isLoading: false, 
      employee: createMockEmployee({ id: "emp-1", full_name: "John Doe" }) 
    }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ 
      isLoading: false,
      submitAction: mockPunch,
    }));

    render(<MyClockPage />);
    
    act(() => {
      fireEvent.click(screen.getByTestId("punch-btn"));
    });

    await waitFor(() => { expect(mockToast.error).toHaveBeenCalledWith("Network Error"); });
  });

  it("handles adjustment request successfully", async () => {
    const mockSubmit = vi.mocked(api.submitAttendanceAdjustment).mockResolvedValue({} as any);
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ 
      isLoading: false, 
      employee: createMockEmployee({ id: "emp-1", full_name: "John Doe" }) 
    }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ 
      isLoading: false,
    }));

    render(<MyClockPage />);
    
    act(() => {
      fireEvent.click(screen.getByTestId("adjust-btn"));
    });

    expect(screen.getByTestId("adjustment-modal")).toBeInTheDocument();

    act(() => {
      fireEvent.click(screen.getByTestId("submit-modal"));
    });

    await waitFor(() => {
      expect(mockSubmit).toHaveBeenCalledWith({
        employment_id: "employment-123",
        reason: "Forgot",
        requested_punch_time: "2026-05-01T08:00Z",
        time_entry_id: undefined,
      });
    });
    expect(mockToast.success).toHaveBeenCalledWith("ess.clock.adjustment_requested");

    // Close modal
    act(() => {
      fireEvent.click(screen.getByTestId("close-modal"));
    });
    expect(screen.queryByTestId("adjustment-modal")).not.toBeInTheDocument();
  });

  it("handles adjustment request error", async () => {
    vi.mocked(api.submitAttendanceAdjustment).mockRejectedValue(new Error("Invalid time"));
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ 
      isLoading: false, 
      employee: createMockEmployee({ id: "emp-1" }) 
    }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ isLoading: false }));

    render(<MyClockPage />);
    
    act(() => {
      fireEvent.click(screen.getByTestId("adjust-btn"));
    });

    act(() => {
      fireEvent.click(screen.getByTestId("submit-modal"));
    });

    await waitFor(() => { expect(mockToast.error).toHaveBeenCalledWith("Invalid time"); });
  });

  it.each(["matching", "fallback"])("renders the %s employment schedule", (selection) => {
    const today = new Date().toISOString().split("T")[0];
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({ employee: createMockEmployee({ active_employment_id: "employment-123" }) }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn());
    const schedule = (name: string) => ({ date: today, shift_id: name, shift_name: name, start_time: "08:00:00", end_time: "17:00:00", schedule_status: "work", provisional: false });
    const rows = [{ employment_id: "other", schedules: [schedule("First shift")] }];
    if (selection === "matching") rows.push({ employment_id: "employment-123", schedules: [schedule("Matched shift")] });
    vi.mocked(reactQuery.useQuery).mockImplementation((opts: { queryKey?: readonly unknown[] }) =>
      (opts.queryKey?.[0] === "schedules" ? { data: rows } : { data: { timezone: "UTC" } }) as unknown as ReturnType<typeof reactQuery.useQuery>,
    );
    render(<MyClockPage />);
    expect(screen.getByTestId("scheduled-shift-box")).toHaveTextContent(selection === "matching" ? "Matched shift" : "First shift");
  });

  it("renders today's official schedule on the 24h timeline instead of a hardcoded shift", () => {
    const today = new Date().toISOString().split("T")[0];
    vi.mocked(essHooks.useMyProfile).mockReturnValue(createMockUseMyProfile({
      isLoading: false,
      employee: createMockEmployee({ id: "emp-1", active_employment_id: "employment-123" }),
    }));
    vi.mocked(essHooks.useMyClock).mockReturnValue(createMockUseMyClockReturn({ isLoading: false, entries: [] }));
    vi.mocked(reactQuery.useQuery).mockImplementation((opts: { queryKey?: readonly unknown[] }) => {
      if (Array.isArray(opts.queryKey) && opts.queryKey[0] === "schedules") {
        return {
          data: [{
            employment_id: "employment-123",
            employee_id: "emp-1",
            schedules: [{
              date: today,
              shift_id: "shift-night",
              shift_name: "Ca chiều",
              start_time: "14:00:00",
              end_time: "22:00:00",
              schedule_status: "work",
              provisional: false,
            }],
          }],
        } as unknown as ReturnType<typeof reactQuery.useQuery>;
      }
      return { data: { timezone: "UTC" } } as unknown as ReturnType<typeof reactQuery.useQuery>;
    });

    render(<MyClockPage />);
    expect(screen.getByTestId("scheduled-shift-box")).toHaveTextContent("Ca chiều");
    expect(screen.queryByTestId("break-window-box")).not.toBeInTheDocument();
  });
});
