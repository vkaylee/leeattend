import { Link } from "@tanstack/react-router";
import { ArrowLeft, Briefcase, Building2, Calendar, Mail } from "lucide-react";
import { useTranslation } from "react-i18next";

import type { Employee, OrganizationMember } from "@/lib/api";

import Button from "@/components/ui/button";
import StatusBadge from "@/components/ui/status-badge";
import { Typography } from "@/components/ui/typography";
import { useDateTimeFormatter } from "@/hooks/use-datetime";

import type { EmployeeModalState } from "../types/employee-modals";

import { EmployeeDetailActions } from "./employee-detail-actions";

interface EmployeeDetailHeroProps {
  employee: Employee;
  linkedUser: OrganizationMember | undefined;
  openModal: (modal: EmployeeModalState) => void;
}

export function EmployeeDetailHero({ employee, linkedUser, openModal }: EmployeeDetailHeroProps) {
  const { t } = useTranslation();
  const { formatDate } = useDateTimeFormatter();
  const isActive = Boolean(employee.active_employment_id);

  return (
    <>
      {/* ── Breadcrumb & Navigation Bar ─────────────────────────────── */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2 text-xs font-semibold text-slate-500 dark:text-slate-400">
          <Link
            className="flex items-center gap-1.5 hover:text-primary-600 dark:hover:text-primary-400 transition-colors"
            to="/employees"
          >
            <ArrowLeft size={14} />
            <span>{t("employees.title", "Nhân sự")}</span>
          </Link>
          <span className="text-slate-300 dark:text-slate-600">/</span>
          <span className="text-slate-800 dark:text-slate-200 font-bold">{employee.full_name}</span>
          <span className="font-mono text-[10px] px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-500 font-bold">
            {employee.employee_id_number}
          </span>
        </div>

        <Link to="/employees">
          <Button
            className="h-9 text-xs font-bold"
            icon={<ArrowLeft size={14} />}
            variant="ghost"
          >
            {t("common.back_to_list", "Danh sách")}
          </Button>
        </Link>
      </div>

      {/* ── Executive Hero Banner ──────────────────────────────────── */}
      <div className="relative overflow-hidden rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 sm:p-8 shadow-sm">
        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-6">
          <div className="flex items-start sm:items-center gap-5">
            <div className="size-16 sm:size-20 bg-primary-600 text-white rounded-2xl flex items-center justify-center font-bold text-2xl sm:text-3xl shadow-lg shadow-primary-500/20 border-2 border-white dark:border-slate-800 uppercase shrink-0">
              {employee.full_name[0]}
            </div>

            <div className="space-y-1.5 min-w-0">
              <div className="flex flex-wrap items-center gap-2.5">
                <Typography className="text-2xl sm:text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight" variant="h1">
                  {employee.full_name}
                </Typography>
                <StatusBadge variant={isActive ? "success" : "neutral"}>
                  {isActive ? t("employees.table.active").toUpperCase() : t("employees.table.terminated").toUpperCase()}
                </StatusBadge>
              </div>

              <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs text-slate-600 dark:text-slate-300">
                <span className="font-mono font-bold text-primary-600 dark:text-primary-400">
                  {employee.employee_id_number}
                </span>

                {!!employee.job_title && (
                  <span className="flex items-center gap-1.5 font-semibold">
                    <Briefcase className="text-slate-400" size={13} />
                    <span>{employee.job_title}</span>
                  </span>
                )}

                {!!employee.department_name && (
                  <span className="flex items-center gap-1.5 font-semibold">
                    <Building2 className="text-slate-400" size={13} />
                    <span>{employee.department_name}</span>
                  </span>
                )}

                {!!employee.hire_date && (
                  <span className="flex items-center gap-1.5 text-slate-500 dark:text-slate-400">
                    <Calendar className="text-slate-400" size={13} />
                    <span>{t("common.hire_date", "Vào làm")}: {formatDate(employee.hire_date)}</span>
                  </span>
                )}

                {!!linkedUser?.email && (
                  <span className="flex items-center gap-1.5 text-slate-500 dark:text-slate-400">
                    <Mail className="text-slate-400" size={13} />
                    <span>{linkedUser.email}</span>
                  </span>
                )}
              </div>
            </div>
          </div>

          <EmployeeDetailActions employee={employee} isActive={isActive} openModal={openModal} />
        </div>
      </div>

    </>
  );
}
