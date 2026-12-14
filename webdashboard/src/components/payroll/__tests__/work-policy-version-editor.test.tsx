import { fireEvent, render, screen } from "@testing-library/react";

import { describe, expect, it, vi } from "vitest";

import type { WorkPolicyVersion } from "@/lib/api/payroll";

import { WorkPolicyVersionEditor } from "../work-policy-version-editor";

vi.mock("react-i18next", () => ({
  useTranslation: () => ({ t: (key: string, fallback?: string) => fallback ?? key }),
}));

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

const references = { overtimeVersions: [{ id: "overtime-1", label: "Overtime" }], patterns: [], salaryComponents: [] };

function props(onDirtyChange: (dirty: boolean) => void) {
  return {
    canManage: true, conflictMessage: null, isPublishing: false, isSaving: false,
    isValidating: false, onDirtyChange, onPublish: vi.fn(), onReload: vi.fn(),
    onSaveDraft: vi.fn(), onValidate: vi.fn(), references, validation: null, version,
  };
}

describe("WorkPolicyVersionEditor reset behavior", () => {
  it("resets edits on version or callback identity changes but retains auto-close selection", () => {
    const onDirtyChange = vi.fn();
    const initial = props(onDirtyChange);
    const view = render(<WorkPolicyVersionEditor {...initial} />);
    expect(onDirtyChange).toHaveBeenCalledWith(false);
    fireEvent.click(screen.getByRole("checkbox", { name: "Auto-close previous published version on publish" }));
    fireEvent.change(screen.getByTestId("wp-minutes-per-credit"), { target: { value: "450" } });
    expect(onDirtyChange).toHaveBeenLastCalledWith(true);
    view.rerender(<WorkPolicyVersionEditor {...initial} />);
    expect(screen.getByTestId("wp-minutes-per-credit")).toHaveValue(450);

    const equivalentVersion = { ...version };
    view.rerender(<WorkPolicyVersionEditor {...initial} version={equivalentVersion} />);
    expect(screen.getByTestId("wp-minutes-per-credit")).toHaveValue(480);
    expect(onDirtyChange).toHaveBeenLastCalledWith(false);
    fireEvent.click(screen.getByTestId("publish-work-policy-btn"));
    expect(initial.onPublish).toHaveBeenCalledWith(false);

    fireEvent.change(screen.getByTestId("wp-minutes-per-credit"), { target: { value: "420" } });
    const replacementCallback = vi.fn();
    view.rerender(<WorkPolicyVersionEditor {...initial} onDirtyChange={replacementCallback} version={equivalentVersion} />);
    expect(screen.getByTestId("wp-minutes-per-credit")).toHaveValue(480);
    expect(replacementCallback).toHaveBeenCalledWith(false);
    expect(screen.getByRole("checkbox", { name: "Auto-close previous published version on publish" })).not.toBeChecked();
  });

  it("notifies the parent after the reset form is committed", () => {
    const observedValues: number[] = [];
    const onDirtyChange = (dirty: boolean) => {
      if (!dirty) {
        const input = screen.queryByTestId<HTMLInputElement>("wp-minutes-per-credit");
        if (input) observedValues.push(input.valueAsNumber);
      }
    };
    const initial = props(onDirtyChange);
    const view = render(<WorkPolicyVersionEditor {...initial} />);
    fireEvent.change(screen.getByTestId("wp-minutes-per-credit"), { target: { value: "450" } });
    view.rerender(<WorkPolicyVersionEditor {...initial} version={{ ...version, minutes_per_credit: 360 }} />);

    expect(observedValues).toEqual([480, 360]);
    expect(screen.getByTestId("wp-minutes-per-credit")).toHaveValue(360);
  });

  it("resets draft values when the revision changes", () => {
    const initial = props(vi.fn());
    const view = render(<WorkPolicyVersionEditor {...initial} />);
    fireEvent.change(screen.getByTestId("wp-minutes-per-credit"), { target: { value: "450" } });
    view.rerender(<WorkPolicyVersionEditor {...initial} version={{ ...version, row_version: 2, minutes_per_credit: 360 }} />);
    expect(screen.getByTestId("wp-minutes-per-credit")).toHaveValue(360);
    expect(screen.getByTestId("save-work-policy-draft-btn")).toBeDisabled();
  });
});
