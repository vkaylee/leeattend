import { AlertTriangle, CheckCircle2, RefreshCw, Save, ShieldCheck } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";

import type {
  MonthlyDenominator,
  PayMethod,
  WorkPolicyValidationResponse,
  WorkPolicyVersion,
  WorkPolicyVersionFields,
} from "@/lib/api/payroll";

import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";

import type { ReferenceOptions } from "./work-policy-fieldset-types";

import { AttendanceCreditFieldset } from "./work-policy-attendance-credit-fieldset";
import { EffectiveWindowFieldset } from "./work-policy-effective-window-fieldset";
import { LinkedReferencesFieldset } from "./work-policy-linked-references-fieldset";
import { PayBasisFieldset } from "./work-policy-pay-basis-fieldset";

interface WorkPolicyVersionEditorProps {
  canManage: boolean;
  conflictMessage: string | null;
  isPublishing: boolean;
  isSaving: boolean;
  isValidating: boolean;
  onDirtyChange?: (dirty: boolean) => void;
  onPublish: (autoClosePrevious: boolean) => void;
  onReload: () => void;
  onSaveDraft: (fields: WorkPolicyVersionFields) => void;
  onValidate: () => void;
  references: ReferenceOptions;
  validation: WorkPolicyValidationResponse | null;
  version: WorkPolicyVersion;
}

function fieldsFromVersion(v: WorkPolicyVersion): WorkPolicyVersionFields {
  return {
    effective_from: v.effective_from,
    effective_to: v.effective_to ?? null,
    minutes_per_credit: v.minutes_per_credit,
    work_unit_minutes: v.work_unit_minutes,
    rounding_policy: v.rounding_policy,
    early_arrival_strategy: v.early_arrival_strategy,
    late_arrival_grace_minutes: v.late_arrival_grace_minutes,
    early_ot_enabled: v.early_ot_enabled,
    early_ot_qualification_grace_minutes: v.early_ot_qualification_grace_minutes,
    early_ot_max_minutes: v.early_ot_max_minutes ?? null,
    break_auto_deduct: v.break_auto_deduct,
    break_is_overtime: v.break_is_overtime,
    ot_aggregation_mode: v.ot_aggregation_mode,
    working_pattern_id: v.working_pattern_id ?? null,
    pay_method: v.pay_method,
    monthly_denominator: v.monthly_denominator ?? null,
    monthly_standard_days: v.monthly_standard_days ?? null,
    rate_component_definition_id: v.rate_component_definition_id ?? null,
    paid_leave_credit_mode: v.paid_leave_credit_mode,
    overtime_policy_version_id: v.overtime_policy_version_id,
  };
}

function versionStatusClass(status: WorkPolicyVersion["status"]) {
  if (status === "published") return "bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300";
  if (status === "draft") return "bg-amber-50 text-amber-700 dark:bg-amber-950/60 dark:text-amber-300";
  return "bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300";
}

function resetIdentityChanged(
  previous: { version: WorkPolicyVersion; id: string; revision: number; onDirtyChange?: (dirty: boolean) => void },
  version: WorkPolicyVersion,
  onDirtyChange?: (dirty: boolean) => void,
) {
  return previous.version !== version || previous.id !== version.id || previous.revision !== version.row_version || previous.onDirtyChange !== onDirtyChange;
}

function WorkPolicyValidationResults({ validation }: { validation: WorkPolicyValidationResponse | null }) {
  const { t } = useTranslation();
  return (
    <>
      {validation ? (
        <div className="space-y-2 border-t border-slate-100 pt-4 dark:border-slate-800" data-testid="work-policy-validation-results">
          {validation.valid ? (
            <div className="rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-xs font-semibold text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-300">
              {t("payroll.work_policies.validation_pass", "Validation passed with 0 blockers.")}
            </div>
          ) : null}
          {validation.blockers.map((b, idx) => (
            <div className="rounded-xl border border-rose-200 bg-rose-50 p-3 text-xs text-rose-700 dark:border-rose-800 dark:bg-rose-950/40 dark:text-rose-200" key={`${b.code}-${idx}`}>
              <span className="font-mono font-bold">[{b.code}]</span> {b.message}
            </div>
          ))}
          {validation.warnings.map((w, idx) => (
            <div className="rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-800 dark:border-amber-800 dark:bg-amber-950/40 dark:text-amber-200" key={`${w.code}-${idx}`}>
              <span className="font-mono font-bold">[{w.code}]</span> {w.message}
            </div>
          ))}
        </div>
      ) : null}
    </>
  );
}

export function WorkPolicyVersionEditor({
  canManage,
  conflictMessage,
  isPublishing,
  isSaving,
  isValidating,
  onDirtyChange,
  onPublish,
  onReload,
  onSaveDraft,
  onValidate,
  references,
  validation,
  version,
}: WorkPolicyVersionEditorProps) {
  const { t } = useTranslation();
  const isDraft = version.status === "draft";
  const readOnly = !isDraft || !canManage;

  const [form, setForm] = useState<WorkPolicyVersionFields>(() => fieldsFromVersion(version));
  const [autoClosePrevious, setAutoClosePrevious] = useState(true);
  const [isDirty, setIsDirty] = useState(false);
  const [resetIdentity, setResetIdentity] = useState(() => ({ version, id: version.id, revision: version.row_version, onDirtyChange }));

  if (resetIdentityChanged(resetIdentity, version, onDirtyChange)) {
    setResetIdentity({ version, id: version.id, revision: version.row_version, onDirtyChange });
    setForm(fieldsFromVersion(version));
    setIsDirty(false);
  }

  useEffect(() => {
    onDirtyChange?.(false);
  }, [version.id, version.row_version, onDirtyChange, version]);

  const updateField = <K extends keyof WorkPolicyVersionFields>(key: K, value: WorkPolicyVersionFields[K]) => {
    setForm((prev) => ({ ...prev, [key]: value }));
    setIsDirty(true);
    onDirtyChange?.(true);
  };

  const handlePayMethodChange = (nextMethod: PayMethod) => {
    setForm((prev) => {
      if (nextMethod === "monthly") {
        return {
          ...prev,
          pay_method: nextMethod,
          monthly_denominator: prev.monthly_denominator ?? "fixed",
          monthly_standard_days: (prev.monthly_denominator ?? "fixed") === "fixed" ? (prev.monthly_standard_days ?? "22") : null,
          rate_component_definition_id: null,
        };
      }
      return {
        ...prev,
        pay_method: nextMethod,
        monthly_denominator: null,
        monthly_standard_days: null,
        rate_component_definition_id: prev.rate_component_definition_id ?? references.salaryComponents.at(0)?.id ?? null,
      };
    });
    setIsDirty(true);
    onDirtyChange?.(true);
  };

  const handleDenominatorChange = (denom: MonthlyDenominator) => {
    setForm((prev) => ({
      ...prev,
      monthly_denominator: denom,
      monthly_standard_days: denom === "fixed" ? (prev.monthly_standard_days ?? "22") : null,
    }));
    setIsDirty(true);
    onDirtyChange?.(true);
  };

  const hasBlockers = Boolean(validation && !validation.valid);

  return (
    <div className="space-y-6 rounded-2xl border border-slate-200 bg-white p-6 dark:border-slate-800 dark:bg-slate-900" data-testid="work-policy-version-editor">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4 dark:border-slate-800">
        <div>
          <div className="flex items-center gap-2">
            <Typography className="text-base font-bold text-slate-800 dark:text-slate-100" variant="h3">
              {version.group_name} · v{version.version_no}
            </Typography>
            <span
              className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${versionStatusClass(version.status)}`}
              data-testid="work-policy-version-status"
            >
              {version.status}
            </span>
            <span className="font-mono text-xs text-slate-400">rev {version.row_version}</span>
          </div>
          <Typography align={null} as="p" className="mt-0.5 text-xs text-slate-500 dark:text-slate-400" variant={null}>
            {isDraft
              ? t("payroll.work_policies.draft_editable_hint", "Editable draft. Validate and publish to make immutable and active.")
              : t("payroll.work_policies.published_readonly_hint", "Published versions are immutable. Clone into a new draft to change rules.")}
          </Typography>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button data-testid="validate-work-policy-btn" disabled={isValidating} onClick={onValidate} size="sm" variant="outline">
            <ShieldCheck className="mr-1.5 h-3.5 w-3.5" />
            {t("payroll.work_policies.validate", "Validate")}
          </Button>
          {!readOnly ? (
            <>
              <Button
                data-testid="save-work-policy-draft-btn"
                disabled={isSaving || !isDirty}
                onClick={() => { onSaveDraft(form); }}
                size="sm"
                variant="outline"
              >
                <Save className="mr-1.5 h-3.5 w-3.5" />
                {t("payroll.work_policies.save_draft", "Save Draft")}
              </Button>
              <Button
                data-testid="publish-work-policy-btn"
                disabled={isPublishing || isDirty || hasBlockers}
                onClick={() => { onPublish(autoClosePrevious); }}
                size="sm"
                variant="primary"
              >
                <CheckCircle2 className="mr-1.5 h-3.5 w-3.5" />
                {t("payroll.work_policies.publish", "Publish")}
              </Button>
            </>
          ) : null}
        </div>
      </div>

      {conflictMessage ? (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-rose-200 bg-rose-50 p-3 text-xs text-rose-800 dark:border-rose-800 dark:bg-rose-950/40 dark:text-rose-200" data-testid="work-policy-conflict-banner" role="alert">
          <div className="flex items-center gap-2">
            <AlertTriangle className="h-4 w-4 shrink-0" />
            <span>{conflictMessage}</span>
          </div>
          <Button onClick={onReload} size="sm" variant="outline">
            <RefreshCw className="mr-1 h-3.5 w-3.5" />
            {t("common.refresh", "Reload latest")}
          </Button>
        </div>
      ) : null}

      <EffectiveWindowFieldset autoClosePrevious={autoClosePrevious} canManage={canManage} form={form} isDraft={isDraft} readOnly={readOnly} setAutoClosePrevious={setAutoClosePrevious} updateField={updateField} />
      <AttendanceCreditFieldset form={form} readOnly={readOnly} updateField={updateField} />
      <PayBasisFieldset form={form} handleDenominatorChange={handleDenominatorChange} handlePayMethodChange={handlePayMethodChange} readOnly={readOnly} references={references} updateField={updateField} />
      <LinkedReferencesFieldset form={form} readOnly={readOnly} references={references} updateField={updateField} />

      <WorkPolicyValidationResults validation={validation} />
    </div>
  );
}
