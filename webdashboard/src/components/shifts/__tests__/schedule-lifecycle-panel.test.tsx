import type { ReactElement } from "react";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";

import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { EmployeeSchedule } from "@/lib/api";

import { BatchSchedulePublishBar, ScheduleLifecyclePanel } from "../schedule-lifecycle-panel";

const api = vi.hoisted(() => ({
  commitScheduleReplan: vi.fn(),
  fetchScheduleEvidence: vi.fn(),
  fetchScheduleHistory: vi.fn(),
  previewScheduleReplan: vi.fn(),
  previewSchedules: vi.fn(),
  publishRotatingSchedules: vi.fn(),
}));

vi.mock("@/lib/api", () => api);
vi.mock("@/hooks/use-organization", () => ({ useOrganization: () => ({ organization: { timezone: "UTC" } }) }));
vi.mock("@/utils/uuid", () => ({ generateUUID: () => "retry-key" }));
vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (key: string) => key }) }));
vi.mock("@/components/ui/combobox", () => ({
  Combobox: ({ onChange, options, value }: {
    onChange: (value: string) => void;
    options: { label: string; value: string }[];
    value: string;
  }) => (
    <select aria-label="date" onChange={(event) => { onChange(event.target.value); }} value={value}>
      {options.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
    </select>
  ),
}));

const days = [new Date(2026, 4, 1), new Date(2026, 4, 2)];
const schedule: EmployeeSchedule = {
  employment_id: "employment-1",
  full_name: "Employee",
  schedules: [{ date: "2026-05-01", revision_number: 3, source: "roster", timezone: "UTC" }],
};
const publishPreview = { preview_id: "publish-preview", preview_hash: "publish-hash", data: [] };
const replanPreview = { preview_id: "replan-preview", preview_hash: "replan-hash", diff_hash: "diff-hash", diff: {} };
const replacement = {
  status: "work", source: "manual", shift_version_id: "shift-version-1",
  intervals: [{ sort_order: 0, start: "08:00", end: "16:00", breaks: [] }],
};

function evidence(revision: number) {
  return {
    revisions: [{ revision_id: `revision-${revision}`, revision_number: revision, state: "published" }],
    segments: [{ schedule_revision_id: `revision-${revision}`, selected_shift_version_id: "shift-version-1", scheduled_start_at: "08:00:00", scheduled_end_at: "16:00:00" }],
    closure_days: [], diff_chain: [], audit_actions: [], events: [],
  };
}

function setup(element: ReactElement) {
  const client = new QueryClient({ defaultOptions: { mutations: { retry: false }, queries: { retry: false } } });
  return render(<QueryClientProvider client={client}>{element}</QueryClientProvider>);
}

function button(name: string) {
  return screen.getByRole("button", { name: `scheduleLifecycle.${name}` });
}

beforeEach(() => {
  vi.resetAllMocks();
  api.previewSchedules.mockResolvedValue({ data: publishPreview });
  api.previewScheduleReplan.mockResolvedValue({ data: replanPreview });
  api.fetchScheduleEvidence.mockResolvedValue({ data: evidence(3) });
  api.publishRotatingSchedules.mockResolvedValue({ data: {} });
  api.commitScheduleReplan.mockResolvedValue({ data: {} });
});

describe("ScheduleLifecyclePanel", () => {
  it("gửi preview và publish cùng scope, hash; retry lỗi giữ idempotency key", async () => {
    const user = userEvent.setup();
    api.publishRotatingSchedules.mockRejectedValueOnce(new Error("request failed"));
    setup(<ScheduleLifecyclePanel employeeSchedule={schedule} weekDays={days} />);
    await user.type(screen.getByLabelText(/scheduleLifecycle.reasonLabel/), "  staffing  ");
    await user.click(button("preview"));
    await waitFor(() => { expect(button("publish")).toBeEnabled(); });
    const scope = {
      employment_ids: ["employment-1"], start_date: "2026-05-01", end_date: "2026-05-02",
      timezone: "UTC", approval_instance_id: null, reason: "staffing", retroactive: false,
      expected_revisions: { "employment-1:2026-05-01": 3, "employment-1:2026-05-02": 0 },
    };
    expect(api.previewSchedules).toHaveBeenCalledWith({ ...scope, mode: "rotating" });
    await user.click(button("publish"));
    await screen.findByRole("alert");
    await user.click(button("publish"));
    await waitFor(() => { expect(api.publishRotatingSchedules).toHaveBeenCalledTimes(2); });
    expect(api.publishRotatingSchedules).toHaveBeenNthCalledWith(1, { ...scope, preview_id: "publish-preview", preview_hash: "publish-hash" }, "retry-key");
    expect(api.publishRotatingSchedules).toHaveBeenNthCalledWith(2, { ...scope, preview_id: "publish-preview", preview_hash: "publish-hash" }, "retry-key");
    await waitFor(() => { expect(button("publish")).toBeDisabled(); });
  });

  it("ẩn publish preview khi employment, khoảng ngày, revision hoặc reason đổi", async () => {
    const user = userEvent.setup();
    const view = setup(<ScheduleLifecyclePanel employeeSchedule={schedule} weekDays={days} />);
    await user.click(button("preview"));
    await waitFor(() => { expect(button("publish")).toBeEnabled(); });
    view.rerender(<QueryClientProvider client={new QueryClient()}><ScheduleLifecyclePanel employeeSchedule={{ ...schedule, employment_id: "employment-2" }} weekDays={days} /></QueryClientProvider>);
    expect(button("publish")).toBeDisabled();
    view.rerender(<QueryClientProvider client={new QueryClient()}><ScheduleLifecyclePanel employeeSchedule={schedule} weekDays={[days[0], new Date(2026, 4, 3)]} /></QueryClientProvider>);
    expect(button("publish")).toBeDisabled();
    view.rerender(<QueryClientProvider client={new QueryClient()}><ScheduleLifecyclePanel employeeSchedule={{ ...schedule, schedules: [{ ...schedule.schedules[0], revision_number: 4 }] }} weekDays={days} /></QueryClientProvider>);
    expect(button("publish")).toBeDisabled();
    view.rerender(<QueryClientProvider client={new QueryClient()}><ScheduleLifecyclePanel employeeSchedule={schedule} weekDays={days} /></QueryClientProvider>);
    expect(button("publish")).toBeEnabled();
    await user.type(screen.getByLabelText(/scheduleLifecycle.reasonLabel/), "changed");
    expect(button("publish")).toBeDisabled();
    expect(api.publishRotatingSchedules).not.toHaveBeenCalled();
  });

  it("gửi replan với revision từ evidence và retry giữ preview, diff hash và key", async () => {
    const user = userEvent.setup();
    api.commitScheduleReplan.mockRejectedValueOnce(new Error("request failed"));
    setup(<ScheduleLifecyclePanel employeeSchedule={schedule} weekDays={days} />);
    await user.type(screen.getByLabelText(/scheduleLifecycle.reasonLabel/), "  coverage  ");
    await user.click(button("evidence"));
    await waitFor(() => { expect(button("replan")).toBeEnabled(); });
    expect(api.fetchScheduleEvidence).toHaveBeenCalledWith("employment-1", "2026-05-01");
    await user.click(button("replan"));
    await screen.findByRole("button", { name: "scheduleLifecycle.confirmReplan" });
    const payload = { expected_revision: 3, reason: "coverage", replacement };
    expect(api.previewScheduleReplan).toHaveBeenCalledWith("employment-1", "2026-05-01", payload);
    await user.click(button("confirmReplan"));
    await screen.findByRole("alert");
    await user.click(button("confirmReplan"));
    await waitFor(() => { expect(api.commitScheduleReplan).toHaveBeenCalledTimes(2); });
    const committed = { ...payload, preview_id: "replan-preview", preview_hash: "replan-hash", confirm_diff_hash: "diff-hash" };
    expect(api.commitScheduleReplan).toHaveBeenNthCalledWith(1, "employment-1", "2026-05-01", committed, "retry-key");
    expect(api.commitScheduleReplan).toHaveBeenNthCalledWith(2, "employment-1", "2026-05-01", committed, "retry-key");
    await waitFor(() => { expect(screen.queryByRole("button", { name: "scheduleLifecycle.confirmReplan" })).not.toBeInTheDocument(); });
  });

  it("ẩn replan preview khi đổi reason, revision evidence hoặc ngày", async () => {
    const user = userEvent.setup();
    setup(<ScheduleLifecyclePanel employeeSchedule={schedule} weekDays={days} />);
    const reason = screen.getByLabelText(/scheduleLifecycle.reasonLabel/);
    await user.type(reason, "coverage");
    await user.click(button("evidence"));
    await waitFor(() => { expect(button("replan")).toBeEnabled(); });
    await user.click(button("replan"));
    await screen.findByRole("button", { name: "scheduleLifecycle.confirmReplan" });
    await user.type(reason, " changed");
    expect(screen.queryByRole("button", { name: "scheduleLifecycle.confirmReplan" })).not.toBeInTheDocument();
    fireEvent.change(reason, { target: { value: "coverage" } });
    expect(button("confirmReplan")).toBeEnabled();
    api.fetchScheduleEvidence.mockResolvedValueOnce({ data: evidence(4) });
    await user.click(button("evidence"));
    await waitFor(() => { expect(screen.queryByRole("button", { name: "scheduleLifecycle.confirmReplan" })).not.toBeInTheDocument(); });
    await user.click(button("replan"));
    await screen.findByRole("button", { name: "scheduleLifecycle.confirmReplan" });
    expect(api.previewScheduleReplan).toHaveBeenLastCalledWith("employment-1", "2026-05-01", { expected_revision: 4, reason: "coverage", replacement });
    await user.selectOptions(screen.getByLabelText("date"), "2026-05-02");
    expect(screen.queryByRole("button", { name: "scheduleLifecycle.confirmReplan" })).not.toBeInTheDocument();
    expect(button("replan")).toBeDisabled();
    expect(api.commitScheduleReplan).not.toHaveBeenCalled();
  });
});

describe("BatchSchedulePublishBar", () => {
  it("preview và publish nhiều employment với revision từng ngày", async () => {
    const user = userEvent.setup();
    const other = { employment_id: "employment-2", schedules: [{ date: "2026-05-02", source: "roster", revision_number: 7 }] };
    setup(<BatchSchedulePublishBar days={days} schedules={[schedule, other]} />);
    await user.click(button("preview"));
    await waitFor(() => { expect(button("publish")).toBeEnabled(); });
    const scope = {
      employment_ids: ["employment-1", "employment-2"], start_date: "2026-05-01", end_date: "2026-05-02",
      timezone: "UTC", approval_instance_id: null, reason: "scheduleLifecycle.publish", retroactive: false,
      expected_revisions: { "employment-1:2026-05-01": 3, "employment-1:2026-05-02": 0, "employment-2:2026-05-01": 0, "employment-2:2026-05-02": 7 },
    };
    expect(api.previewSchedules).toHaveBeenCalledWith({ ...scope, mode: "rotating" });
    await user.click(button("publish"));
    await waitFor(() => { expect(api.publishRotatingSchedules).toHaveBeenCalledWith({ ...scope, preview_id: "publish-preview", preview_hash: "publish-hash" }, "retry-key"); });
  });
});
