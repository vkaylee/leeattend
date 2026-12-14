import { useTranslation } from "react-i18next";

import type { ReferenceOptions, WorkPolicyFieldsetProps } from "./work-policy-fieldset-types";

interface Props extends WorkPolicyFieldsetProps {
  references: ReferenceOptions;
}

export function LinkedReferencesFieldset({ form, readOnly, references, updateField }: Props) {
  const { t } = useTranslation();

  return (
    <fieldset className="space-y-3 border-t border-slate-100 pt-4 dark:border-slate-800" disabled={readOnly}>
      <legend className="text-xs font-bold uppercase tracking-wider text-slate-500">
        4. {t("payroll.work_policies.section_references", "Overtime Policy & Working Pattern")}
      </legend>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.overtime_policy_version", "Published Overtime Policy Version")}
          <select
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            data-testid="wp-ot-version"
            onChange={(e) => { updateField("overtime_policy_version_id", e.target.value); }}
            value={form.overtime_policy_version_id}
          >
            <option value="">--</option>
            {references.overtimeVersions.map((ov) => (
              <option key={ov.id} value={ov.id}>{ov.label}</option>
            ))}
          </select>
        </label>
        <label className="text-xs font-medium text-slate-700 dark:text-slate-300">
          {t("payroll.work_policies.working_pattern", "Default Working Pattern (Optional)")}
          <select
            className="mt-1 w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm disabled:opacity-60 dark:border-slate-700 dark:bg-slate-950"
            onChange={(e) => { updateField("working_pattern_id", e.target.value || null); }}
            value={form.working_pattern_id ?? ""}
          >
            <option value="">--</option>
            {references.patterns.map((p) => (
              <option key={p.id} value={p.id}>{p.label}</option>
            ))}
          </select>
        </label>
      </div>
    </fieldset>
  );
}
