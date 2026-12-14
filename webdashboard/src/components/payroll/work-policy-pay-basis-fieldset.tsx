import { useTranslation } from "react-i18next";

import type { MonthlyDenominator, PaidLeaveCreditMode, PayMethod } from "@/lib/api/payroll";

import type { ReferenceOptions, WorkPolicyFieldsetProps } from "./work-policy-fieldset-types";

interface Props extends WorkPolicyFieldsetProps {
  handleDenominatorChange: (denom: MonthlyDenominator) => void;
  handlePayMethodChange: (method: PayMethod) => void;
  references: ReferenceOptions;
}

export function PayBasisFieldset({ form, handleDenominatorChange, handlePayMethodChange, readOnly, references, updateField }: Props) {
  const { t } = useTranslation();

  return (
    <fieldset className="space-y-3 border-t border-slate-100 pt-4 dark:border-slate-800" disabled={readOnly}>
      <legend className="text-xs font-bold uppercase tracking-wider text-slate-500">
        3. {t("payroll.work_policies.section_pay_basis", "Pay Basis & Leave Credit")}
      </legend>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.pay_method", "Pay Method")}
          <select
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            data-testid="wp-pay-method"
            onChange={(e) => { handlePayMethodChange(e.target.value as PayMethod); }}
            value={form.pay_method}
          >
            <option value="monthly">monthly</option>
            <option value="hourly">hourly</option>
            <option value="shift">shift</option>
          </select>
        </label>

        {form.pay_method === "monthly" ? (
          <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
            {t("payroll.work_policies.monthly_denominator", "Monthly Denominator")}
            <select
              className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
              data-testid="wp-monthly-denominator"
              onChange={(e) => { handleDenominatorChange(e.target.value as MonthlyDenominator); }}
              value={form.monthly_denominator ?? "fixed"}
            >
              <option value="fixed">fixed</option>
              <option value="schedule">schedule</option>
            </select>
          </label>
        ) : null}

        {form.pay_method === "monthly" && form.monthly_denominator === "fixed" ? (
          <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
            {t("payroll.work_policies.monthly_standard_days", "Standard Days / Month")}
            <input
              className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
              data-testid="wp-monthly-standard-days"
              onChange={(e) => { updateField("monthly_standard_days", e.target.value); }}
              step="0.5"
              type="number"
              value={form.monthly_standard_days ?? ""}
            />
          </label>
        ) : null}

        {form.pay_method !== "monthly" ? (
          <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
            {t("payroll.work_policies.rate_component", "Rate Salary Component")}
            <select
              className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
              data-testid="wp-rate-component"
              onChange={(e) => { updateField("rate_component_definition_id", e.target.value || null); }}
              value={form.rate_component_definition_id ?? ""}
            >
              <option value="">--</option>
              {references.salaryComponents.map((c) => (
                <option key={c.id} value={c.id}>{c.label}</option>
              ))}
            </select>
          </label>
        ) : null}

        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.paid_leave_credit_mode", "Paid Leave Credit")}
          <select
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            onChange={(e) => { updateField("paid_leave_credit_mode", e.target.value as PaidLeaveCreditMode); }}
            value={form.paid_leave_credit_mode}
          >
            <option value="standard_day">standard_day</option>
            <option value="scheduled_minutes">scheduled_minutes</option>
            <option value="unpaid">unpaid</option>
          </select>
        </label>
      </div>
    </fieldset>
  );
}
