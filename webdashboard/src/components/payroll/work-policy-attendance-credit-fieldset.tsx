import { useTranslation } from "react-i18next";

import type { EarlyArrivalStrategy, OTAggregationMode, RoundingPolicy } from "@/lib/api/payroll";

import type { WorkPolicyFieldsetProps } from "./work-policy-fieldset-types";

type Props = WorkPolicyFieldsetProps;

export function AttendanceCreditFieldset({ form, readOnly, updateField }: Props) {
  const { t } = useTranslation();

  return (
    <fieldset className="space-y-3 border-t border-slate-100 pt-4 dark:border-slate-800" disabled={readOnly}>
      <legend className="text-xs font-bold uppercase tracking-wider text-slate-500">
        2. {t("payroll.work_policies.section_attendance", "Attendance & Work Credit")}
      </legend>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.minutes_per_credit", "Minutes per Credit")}
          <input
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            data-testid="wp-minutes-per-credit"
            min={1}
            onChange={(e) => { updateField("minutes_per_credit", Number(e.target.value) || 0); }}
            type="number"
            value={form.minutes_per_credit}
          />
        </label>
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.work_unit_minutes", "Work Unit (min)")}
          <input
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            min={1}
            onChange={(e) => { updateField("work_unit_minutes", Number(e.target.value) || 1); }}
            type="number"
            value={form.work_unit_minutes}
          />
        </label>
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.rounding", "Rounding Policy")}
          <select
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            onChange={(e) => { updateField("rounding_policy", e.target.value as RoundingPolicy); }}
            value={form.rounding_policy}
          >
            <option value="none">none</option>
            <option value="floor">floor</option>
            <option value="round">round</option>
            <option value="ceil">ceil</option>
          </select>
        </label>
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.early_arrival", "Early Arrival Strategy")}
          <select
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            onChange={(e) => { updateField("early_arrival_strategy", e.target.value as EarlyArrivalStrategy); }}
            value={form.early_arrival_strategy}
          >
            <option value="clamp">clamp</option>
            <option value="allow">allow</option>
            <option value="block">block</option>
          </select>
        </label>
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.late_grace", "Late Grace (min)")}
          <input
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            min={0}
            onChange={(e) => { updateField("late_arrival_grace_minutes", Number(e.target.value) || 0); }}
            type="number"
            value={form.late_arrival_grace_minutes}
          />
        </label>
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.ot_aggregation", "OT Aggregation")}
          <select
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            onChange={(e) => { updateField("ot_aggregation_mode", e.target.value as OTAggregationMode); }}
            value={form.ot_aggregation_mode}
          >
            <option value="aggregate">aggregate</option>
            <option value="per_segment">per_segment</option>
          </select>
        </label>
      </div>

      <div className="flex flex-wrap gap-6 pt-1 text-xs text-slate-700 dark:text-slate-300">
        <label className="flex items-center gap-2">
          <input checked={form.break_auto_deduct} onChange={(e) => { updateField("break_auto_deduct", e.target.checked); }} type="checkbox" />
          {t("payroll.work_policies.break_auto_deduct", "Auto-deduct break")}
        </label>
        <label className="flex items-center gap-2">
          <input checked={form.break_is_overtime} onChange={(e) => { updateField("break_is_overtime", e.target.checked); }} type="checkbox" />
          {t("payroll.work_policies.break_is_overtime", "Worked break counts as OT")}
        </label>
        <label className="flex items-center gap-2">
          <input checked={form.early_ot_enabled} onChange={(e) => { updateField("early_ot_enabled", e.target.checked); }} type="checkbox" />
          {t("payroll.work_policies.early_ot_enabled", "Enable early OT")}
        </label>
      </div>

      {form.early_ot_enabled ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
            {t("payroll.work_policies.early_ot_grace", "Early OT Qualification Grace (min)")}
            <input
              className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
              min={0}
              onChange={(e) => { updateField("early_ot_qualification_grace_minutes", Number(e.target.value) || 0); }}
              type="number"
              value={form.early_ot_qualification_grace_minutes}
            />
          </label>
          <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
            {t("payroll.work_policies.early_ot_max", "Early OT Max (min, optional)")}
            <input
              className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
              min={0}
              onChange={(e) => { updateField("early_ot_max_minutes", e.target.value === "" ? null : Number(e.target.value)); }}
              type="number"
              value={form.early_ot_max_minutes ?? ""}
            />
          </label>
        </div>
      ) : null}
    </fieldset>
  );
}
