import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";

interface WorkPolicyCreateGroupFormProps {
  code: string;
  description: string;
  isSubmitDisabled: boolean;
  name: string;
  onCancel: () => void;
  onCodeChange: (value: string) => void;
  onDescriptionChange: (value: string) => void;
  onNameChange: (value: string) => void;
  onSubmit: () => void;
}

export function WorkPolicyCreateGroupForm({
  code,
  description,
  isSubmitDisabled,
  name,
  onCancel,
  onCodeChange,
  onDescriptionChange,
  onNameChange,
  onSubmit,
}: WorkPolicyCreateGroupFormProps) {
  const { t } = useTranslation();

  return (
    <form
      className="space-y-4 rounded-2xl border border-primary-200 bg-primary-50/30 p-5 dark:border-primary-800 dark:bg-primary-950/20"
      data-testid="create-work-policy-group-form"
      onSubmit={(e) => {
        e.preventDefault();
        if (!code.trim() || !name.trim()) return;
        onSubmit();
      }}
    >
      <Typography className="text-sm font-bold text-slate-800 dark:text-slate-100" variant="h3">
        {t("payroll.work_policies.create_group_title", "Create Work Policy Group (Draft v1)")}
      </Typography>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <input
          aria-label={t("payroll.work_policies.group_code", "Group Code")}
          className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-950"
          data-testid="new-wp-code"
          onChange={(e) => { onCodeChange(e.target.value); }}
          placeholder="e.g. SHIFT-PROD"
          required
          value={code}
        />
        <input
          aria-label={t("payroll.work_policies.group_name", "Group Name")}
          className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-950"
          data-testid="new-wp-name"
          onChange={(e) => { onNameChange(e.target.value); }}
          placeholder="Production Shift Policy"
          required
          value={name}
        />
        <input
          aria-label={t("common.description", "Description")}
          className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-950"
          onChange={(e) => { onDescriptionChange(e.target.value); }}
          placeholder={t("common.description", "Description")}
          value={description}
        />
      </div>
      <div className="flex justify-end gap-2">
        <Button onClick={onCancel} size="sm" variant="ghost">
          {t("common.cancel", "Cancel")}
        </Button>
        <Button
          data-testid="submit-new-wp-group-btn"
          disabled={isSubmitDisabled}
          size="sm"
          type="submit"
          variant="primary"
        >
          {t("common.create", "Create")}
        </Button>
      </div>
    </form>
  );
}
