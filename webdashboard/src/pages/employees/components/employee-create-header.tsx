import { ArrowLeft, UserCircle } from "lucide-react";
import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";

interface EmployeeCreateHeaderProps {
  isPending: boolean;
  isSubmitDisabled: boolean;
  onCancel: () => void;
  reuseSelected: boolean;
}

export function EmployeeCreateHeader({ isPending, isSubmitDisabled, onCancel, reuseSelected }: EmployeeCreateHeaderProps) {
  const { t } = useTranslation();
  return (
    <header className="flex flex-col gap-5 border-b border-slate-200/80 pb-6 dark:border-slate-800/80 lg:flex-row lg:items-center lg:justify-between">
      <div className="flex items-center gap-3 sm:gap-4">
        <Button aria-label={t("common.back", { defaultValue: "Quay lại" })} className="shrink-0 p-3" onClick={onCancel} size="icon" type="button" variant="ghost"><ArrowLeft size={18} /></Button>
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border border-primary-200/70 bg-primary-50 text-primary-600 dark:border-primary-800/60 dark:bg-primary-950/50 dark:text-primary-400"><UserCircle aria-hidden="true" size={22} /></div>
          <div className="min-w-0">
            <Typography className="text-2xl font-bold tracking-tight text-slate-900 dark:text-slate-100" tabIndex={-1} variant="h1">{t("employees.form.add_title")}</Typography>
            <Typography className="mt-1 text-sm text-slate-500 dark:text-slate-400" variant="p">{t("employees.form.subtitle")}</Typography>
          </div>
        </div>
      </div>
      <div className="grid w-full grid-cols-2 gap-3 lg:w-auto">
        <Button onClick={onCancel} size="lg" type="button" variant="outline">{t("employees.form.cancel").toUpperCase()}</Button>
        <Button data-testid="save-employee-btn" disabled={isSubmitDisabled} form="employee-create-form" loading={isPending} size="lg" type="submit" variant="secondary">
          {reuseSelected ? t("employees.preflight.confirm_reuse_submit", { defaultValue: "Tạo giai đoạn mới" }).toUpperCase() : t("employees.form.save").toUpperCase()}
        </Button>
      </div>
    </header>
  );
}
