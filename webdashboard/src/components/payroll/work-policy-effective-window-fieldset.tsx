import { useTranslation } from "react-i18next";

import type { WorkPolicyFieldsetProps } from "./work-policy-fieldset-types";

interface Props extends WorkPolicyFieldsetProps {
  autoClosePrevious: boolean;
  canManage: boolean;
  isDraft: boolean;
  setAutoClosePrevious: (value: boolean) => void;
}

export function EffectiveWindowFieldset({ autoClosePrevious, canManage, form, isDraft, readOnly, setAutoClosePrevious, updateField }: Props) {
  const { t } = useTranslation();

  return (
    <fieldset className="space-y-3" disabled={readOnly}>
      <legend className="text-xs font-bold uppercase tracking-wider text-slate-500">
        1. {t("payroll.work_policies.section_effective", "Effective Window")}
      </legend>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.effective_from", "Effective From")}
          <input
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            data-testid="wp-effective-from"
            onChange={(e) => { updateField("effective_from", e.target.value); }}
            type="date"
            value={form.effective_from}
          />
        </label>
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.effective_to", "Effective To (Exclusive)")}
          <input
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            data-testid="wp-effective-to"
            onChange={(e) => { updateField("effective_to", e.target.value || null); }}
            type="date"
            value={form.effective_to ?? ""}
          />
        </label>
        {isDraft && canManage ? (
          <label className="flex items-center gap-2 pt-5 text-xs text-slate-600 dark:text-slate-300">
            <input checked={autoClosePrevious} onChange={(e) => { setAutoClosePrevious(e.target.checked); }} type="checkbox" />
            {t("payroll.work_policies.auto_close_previous", "Auto-close previous published version on publish")}
          </label>
        ) : null}
      </div>
    </fieldset>
  );
}
