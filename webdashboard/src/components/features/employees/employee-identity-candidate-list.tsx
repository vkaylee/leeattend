import type { TFunction } from "i18next";

import { Link2, UserCheck } from "lucide-react";

import type { EmployeeMatchCandidate } from "@/lib/api";

import Button from "@/components/ui/button";

interface CandidateListProps {
  candidates: EmployeeMatchCandidate[];
  canRehire: boolean;
  hasStagingLog: boolean;
  isAssigningStaging: boolean;
  onAssignStagingCandidate?: (candidate: EmployeeMatchCandidate) => void;
  onSelectReuse: (candidate: EmployeeMatchCandidate) => void;
  selectedId?: string;
  t: TFunction;
}

function getReasonLabel(reason: EmployeeMatchCandidate["reasons"][number], t: TFunction): string {
  switch (reason) {
    case "national_id_exact":
      return t("employees.preflight.reasons.national_id_exact", { defaultValue: "Trùng CCCD / CMND" });
    case "phone_exact":
      return t("employees.preflight.reasons.phone_exact", { defaultValue: "Trùng số điện thoại" });
    case "name_dob_review":
      return t("employees.preflight.reasons.name_dob_review", { defaultValue: "Trùng họ tên và ngày sinh" });
    case "name_phone_review":
      return t("employees.preflight.reasons.name_phone_review", { defaultValue: "Trùng họ tên và số điện thoại gần đúng" });
    default:
      return String(reason);
  }
}

function CandidateActionButtons({
  candidate,
  canRehire,
  hasStagingLog,
  isAssigningStaging,
  isSelected,
  onAssignStagingCandidate,
  onSelectReuse,
  t,
}: {
  candidate: EmployeeMatchCandidate;
  canRehire: boolean;
  hasStagingLog: boolean;
  isAssigningStaging: boolean;
  isSelected: boolean;
  onAssignStagingCandidate?: (candidate: EmployeeMatchCandidate) => void;
  onSelectReuse: (candidate: EmployeeMatchCandidate) => void;
  t: TFunction;
}) {
  const isTerminated = candidate.status === "terminated";
  const showAssign = hasStagingLog && Boolean(onAssignStagingCandidate);

  return (
    <div className="flex shrink-0 flex-wrap items-center gap-2">
      {showAssign ? (
        <Button
          data-testid={`assign-staging-candidate-${candidate.employee_id}`}
          disabled={isAssigningStaging}
          onClick={() => { onAssignStagingCandidate?.(candidate); }}
          size="sm"
          type="button"
          variant="outline"
        >
          <Link2 aria-hidden="true" size={14} />
          {t("employees.preflight.assign_staging", { defaultValue: "Gán bản ghi chấm công" })}
        </Button>
      ) : null}
      {isTerminated && canRehire ? (
        <Button
          data-testid={`reuse-candidate-${candidate.employee_id}`}
          disabled={isSelected}
          onClick={() => { onSelectReuse(candidate); }}
          size="sm"
          type="button"
          variant={isSelected ? "secondary" : "primary"}
        >
          <UserCheck aria-hidden="true" size={14} />
          {isSelected
            ? t("employees.preflight.selected_for_reuse", { defaultValue: "Đã chọn dùng lại" })
            : t("employees.preflight.reuse_existing", { defaultValue: "Dùng lại nhân viên hiện có" })}
        </Button>
      ) : !isTerminated ? (
        <span className="text-xs font-medium text-rose-600 dark:text-rose-400">
          {t("employees.preflight.active_cannot_duplicate", { defaultValue: "Nhân viên đang hoạt động, không thể tạo trùng" })}
        </span>
      ) : null}
    </div>
  );
}

export function CandidateList({
  candidates,
  canRehire,
  hasStagingLog,
  isAssigningStaging,
  onAssignStagingCandidate,
  onSelectReuse,
  selectedId,
  t,
}: CandidateListProps) {
  return (
    <ul className="space-y-2">
      {candidates.map((candidate) => {
        const isTerminated = candidate.status === "terminated";
        return (
          <li
            className="flex flex-col gap-3 rounded-xl border border-slate-200/80 bg-white p-4 shadow-sm dark:border-slate-700/80 dark:bg-slate-900 sm:flex-row sm:items-center sm:justify-between"
            data-testid={`match-candidate-${candidate.employee_id}`}
            key={candidate.employee_id}
          >
            <div className="min-w-0 space-y-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <span className="font-semibold text-slate-900 dark:text-slate-100">{candidate.display_name}</span>
                <span className="rounded-md bg-slate-100 px-2 py-0.5 font-mono text-xs font-semibold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                  {candidate.employee_code}
                </span>
                <span
                  className={
                    isTerminated
                      ? "rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-semibold text-amber-800 dark:bg-amber-900/50 dark:text-amber-200"
                      : "rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-semibold text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-200"
                  }
                >
                  {isTerminated
                    ? t("employees.preflight.status.terminated", { defaultValue: "Đã nghỉ việc" })
                    : t("employees.preflight.status.active", { defaultValue: "Đang làm việc" })}
                </span>
              </div>
              <div className="flex flex-wrap gap-1.5">
                {candidate.reasons.map((reason) => (
                  <span className="rounded-md bg-slate-100/90 px-2 py-0.5 text-xs text-slate-600 dark:bg-slate-800 dark:text-slate-300" key={reason}>
                    {getReasonLabel(reason, t)}
                  </span>
                ))}
              </div>
            </div>
            <CandidateActionButtons
              candidate={candidate}
              canRehire={canRehire}
              hasStagingLog={hasStagingLog}
              isAssigningStaging={isAssigningStaging}
              isSelected={selectedId === candidate.employee_id}
              onAssignStagingCandidate={onAssignStagingCandidate}
              onSelectReuse={onSelectReuse}
              t={t}
            />
          </li>
        );
      })}
    </ul>
  );
}
