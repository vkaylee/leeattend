import { Link } from "@tanstack/react-router";
import { ArrowRight, ExternalLink, Pencil, Trash2 } from "lucide-react";
import React from "react";

import type { EmployeeAssignmentWithEmployee } from "@/lib/api/employee-assignments";

import Button from "@/components/ui/button";
import { cn } from "@/lib/utils";

import { getStatusColor } from "./assignment-status-color";

export function AssignmentMobileCard({
  assignment,
  formatDate,
  onDelete,
  onEdit,
  t,
}: {
  assignment: EmployeeAssignmentWithEmployee;
  formatDate: (date: string) => string;
  onDelete: (assignment: EmployeeAssignmentWithEmployee) => void;
  onEdit: (assignment: EmployeeAssignmentWithEmployee) => void;
  t: (key: string, options?: { defaultValue?: string }) => string;
}) {
  return (
    <div className="rounded-2xl border border-slate-100 bg-white p-5 shadow-xs transition-all active:scale-[0.99] dark:border-slate-800 dark:bg-slate-900 space-y-4">
      {/* Header: Employee info */}
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-start gap-3 min-w-0">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border border-primary-100 bg-primary-50 text-primary-600 dark:border-primary-800 dark:bg-primary-950 dark:text-primary-400 font-bold uppercase">
            {assignment.employee_name ? assignment.employee_name[0] : "E"}
          </div>
          <div className="min-w-0 flex-1">
            <Link
              className="truncate text-sm font-bold uppercase tracking-tight text-slate-800 dark:text-slate-100 hover:text-primary-600 dark:hover:text-primary-400 flex items-center gap-1"
              params={{ employeeId: assignment.employee_id }}
              search={{ tab: "assignments" }}
              to="/employees/$employeeId"
            >
              <span className="truncate">{assignment.employee_name}</span>
              <ExternalLink className="opacity-50 shrink-0" size={12} />
            </Link>
            {!!assignment.employee_code && (
              <div className="mt-0.5 font-mono text-[10px] font-bold uppercase tracking-wider text-slate-400">
                {assignment.employee_code}
              </div>
            )}
          </div>
        </div>
        <span
          className={cn(
            "text-[9px] font-bold uppercase tracking-widest px-2.5 py-0.5 border rounded-full shadow-xs shrink-0",
            getStatusColor(assignment.status)
          )}
        >
          {assignment.status}
        </span>
      </div>

      {/* Locations */}
      <div className="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-300 bg-slate-50 dark:bg-slate-800/40 px-3 py-2 rounded-xl">
        <span className="truncate">{assignment.home_location_name ?? t("assignments.home_location", { defaultValue: "Trụ sở chính" })}</span>
        <ArrowRight className="text-slate-400 shrink-0" size={12} />
        <span className="truncate text-primary-600 dark:text-primary-400 font-bold">
          {assignment.host_location_name ?? t("assignments.host_location", { defaultValue: "Điểm phái cử" })}
        </span>
      </div>

      {/* Timeline & Notes */}
      <div className="text-xs text-slate-500 dark:text-slate-400 space-y-1">
        <div>
          <span className="font-medium text-slate-400">{t("common.date", { defaultValue: "Thời hạn" })}:</span>{" "}
          <span className="font-semibold text-slate-700 dark:text-slate-300">
            {formatDate(assignment.start_date)}
            {" → "}
            {assignment.end_date ? formatDate(assignment.end_date) : t("assignments.indefinite", { defaultValue: "Chưa xác định" })}
          </span>
        </div>
        {!!assignment.reason && (
          <div className="italic text-slate-500 dark:text-slate-400 text-[11px] line-clamp-2">
            &quot;{assignment.reason}&quot;
          </div>
        )}
      </div>

      {/* Actions */}
      <div className="flex items-center justify-end gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
        <Button
          aria-label={t("assignments.actions.edit", { defaultValue: "Chỉnh sửa phái cử" })}
          className="h-8 text-xs font-semibold"
          icon={<Pencil size={13} />}
          onClick={() => { onEdit(assignment); }}
          size="sm"
          variant="outline"
        >
          {t("common.edit", { defaultValue: "Sửa" })}
        </Button>
        <Button
          aria-label={t("assignments.actions.delete", { defaultValue: "Xóa phái cử" })}
          className="h-8 text-xs font-semibold text-rose-600 hover:text-rose-700 hover:bg-rose-50 dark:hover:bg-rose-950/30"
          icon={<Trash2 size={13} />}
          onClick={() => { onDelete(assignment); }}
          size="sm"
          variant="ghost"
        >
          {t("common.delete", { defaultValue: "Xóa" })}
        </Button>
      </div>
    </div>
  );
}
