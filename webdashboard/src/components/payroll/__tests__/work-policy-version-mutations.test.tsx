import type { ReactNode } from "react";

import { QueryClient, QueryClientProvider, onlineManager } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";

import { afterEach, describe, expect, it, vi } from "vitest";

import type { WorkPolicyVersion } from "@/lib/api/payroll";

import { useWorkPolicyVersionMutations } from "../use-work-policy-version-mutations";

vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (key: string) => key }) }));
vi.mock("@/components/ui/toast", () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }));
vi.mock("@/lib/api/payroll", () => ({
  patchWorkPolicyVersion: vi.fn(),
  publishWorkPolicyVersion: vi.fn(),
  simulateWorkPolicyVersionBatch: vi.fn(),
  validateWorkPolicyVersion: vi.fn().mockResolvedValue({ valid: true, blockers: [], warnings: [] }),
}));

import { validateWorkPolicyVersion } from "@/lib/api/payroll";

const version: WorkPolicyVersion = {
  id: "version-1", group_id: "group-1", group_code: "GROUP", group_name: "Group",
  version_no: 1, status: "draft", row_version: 1, effective_from: "2026-01-01",
  effective_to: null, minutes_per_credit: 480, work_unit_minutes: 1,
  rounding_policy: "none", early_arrival_strategy: "clamp", late_arrival_grace_minutes: 0,
  early_ot_enabled: false, early_ot_qualification_grace_minutes: 0, early_ot_max_minutes: null,
  break_auto_deduct: true, break_is_overtime: false, ot_aggregation_mode: "aggregate",
  working_pattern_id: null, pay_method: "monthly", monthly_denominator: "fixed",
  monthly_standard_days: "22", rate_component_definition_id: null,
  paid_leave_credit_mode: "standard_day", overtime_policy_version_id: "overtime-1",
  created_by: "user-1", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z",
};

afterEach(() => {
  onlineManager.setOnline(true);
  vi.clearAllMocks();
});

describe("work policy mutation selection", () => {
  it("fails without calling the API when selection disappears before validation resumes", async () => {
    onlineManager.setOnline(false);
    const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>;
    const callbacks = { invalidateAll: vi.fn(), setConflictMessage: vi.fn(), setSimResult: vi.fn(), setValidationResult: vi.fn() };
    const { result, rerender } = renderHook(
      ({ activeVersion }: { activeVersion: WorkPolicyVersion | null }) => useWorkPolicyVersionMutations({ activeGroupId: "group-1", activeVersion, ...callbacks }),
      { wrapper, initialProps: { activeVersion: version as WorkPolicyVersion | null } },
    );

    act(() => { result.current.validateMutation.mutate(); });
    await waitFor(() => { expect(result.current.validateMutation.isPaused).toBe(true); });
    rerender({ activeVersion: null });
    act(() => { onlineManager.setOnline(true); });
    await waitFor(() => { expect(result.current.validateMutation.isError).toBe(true); });
    expect(result.current.validateMutation.error?.message).toBe("No work policy version is selected.");
    expect(validateWorkPolicyVersion).not.toHaveBeenCalled();
    expect(callbacks.setValidationResult).not.toHaveBeenCalled();
  });

  it("uses the updated selection when a paused validation resumes", async () => {
    onlineManager.setOnline(false);
    const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>;
    const callbacks = { invalidateAll: vi.fn(), setConflictMessage: vi.fn(), setSimResult: vi.fn(), setValidationResult: vi.fn() };
    const { result, rerender } = renderHook(
      ({ activeGroupId, activeVersion }) => useWorkPolicyVersionMutations({ activeGroupId, activeVersion, ...callbacks }),
      { wrapper, initialProps: { activeGroupId: "group-1", activeVersion: version } },
    );

    act(() => { result.current.validateMutation.mutate(); });
    await waitFor(() => { expect(result.current.validateMutation.isPaused).toBe(true); });
    rerender({ activeGroupId: "group-2", activeVersion: { ...version, id: "version-2" } });
    act(() => { onlineManager.setOnline(true); });
    await waitFor(() => { expect(validateWorkPolicyVersion).toHaveBeenCalledWith("group-2", "version-2"); });
    await waitFor(() => { expect(result.current.validateMutation.isSuccess).toBe(true); });
  });
});
