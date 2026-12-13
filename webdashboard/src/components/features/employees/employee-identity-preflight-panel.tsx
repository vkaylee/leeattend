import type { TFunction } from "i18next";

import { AlertCircle, AlertTriangle, CheckCircle2, Loader2, RefreshCw, ShieldAlert } from "lucide-react";

import type { EmployeeMatchCandidate } from "@/lib/api";
import type { PreflightErrorKind, PreflightStatus } from "@/pages/employees/hooks/use-employee-identity-preflight";

import { CandidateList } from "@/components/features/employees/employee-identity-candidate-list";
import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";

interface PreflightPanelProps {
  candidates: EmployeeMatchCandidate[];
  canRehire: boolean;
  conflictMessage: string | null;
  errorKind: PreflightErrorKind;
  hasStagingLog: boolean;
  isAssigningStaging: boolean;
  onAcknowledgeSoft: () => void;
  onAssignStagingCandidate?: (candidate: EmployeeMatchCandidate) => void;
  onCancelReuse: () => void;
  onRetry: () => void;
  onSelectReuse: (candidate: EmployeeMatchCandidate) => void;
  selectedReuseCandidate: EmployeeMatchCandidate | null;
  softAcknowledged: boolean;
  status: PreflightStatus;
  t: TFunction;
}

function getErrorMessage(errorKind: PreflightErrorKind, t: TFunction): string {
  if (errorKind === "rate_limited") {
    return t("employees.preflight.errors.rate_limited", { defaultValue: "Bạn kiểm tra quá nhanh. Vui lòng chờ một chút rồi thử lại." });
  }
  if (errorKind === "unavailable") {
    return t("employees.preflight.errors.unavailable", { defaultValue: "Dịch vụ kiểm tra trùng nhân viên tạm thời không khả dụng." });
  }
  if (errorKind === "forbidden") {
    return t("employees.preflight.errors.forbidden", { defaultValue: "Bạn không có quyền kiểm tra trùng danh tính." });
  }
  return t("employees.preflight.errors.generic", { defaultValue: "Không thể kiểm tra trùng nhân viên lúc này." });
}

function PreflightStatusBanner({ errorKind, status, t }: { errorKind: PreflightErrorKind; status: PreflightStatus; t: TFunction }) {
  if (status === "loading") {
    return (
      <div className="flex items-center gap-2.5 text-sm text-slate-600 dark:text-slate-300" data-testid="identity-preflight-loading" role="status">
        <Loader2 aria-hidden="true" className="animate-spin" size={16} />
        <span>{t("employees.preflight.loading", { defaultValue: "Đang kiểm tra hồ sơ trùng..." })}</span>
      </div>
    );
  }
  if (status === "stale") {
    return (
      <div className="flex items-center gap-2.5 rounded-xl border border-slate-200 bg-white px-4 py-3 text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300" data-testid="identity-preflight-stale" role="status">
        <RefreshCw aria-hidden="true" size={16} />
        <span>{t("employees.preflight.stale", { defaultValue: "Thông tin định danh đã thay đổi. Đang chờ kiểm tra lại..." })}</span>
      </div>
    );
  }
  if (status === "none") {
    return (
      <div className="flex items-center gap-2.5 rounded-xl border border-emerald-200 bg-emerald-50/80 px-4 py-3 text-sm text-emerald-800 dark:border-emerald-900/60 dark:bg-emerald-950/40 dark:text-emerald-200" data-testid="identity-preflight-none" role="status">
        <CheckCircle2 aria-hidden="true" size={16} />
        <span>{t("employees.preflight.none", { defaultValue: "Chưa phát hiện hồ sơ trùng khớp. Bạn có thể tạo nhân viên mới." })}</span>
      </div>
    );
  }
  if (status === "error") {
    return (
      <div className="flex items-start gap-2.5 rounded-xl border border-rose-200 bg-rose-50/80 px-4 py-3 text-sm text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-200" data-testid="identity-preflight-error" role="alert">
        <AlertCircle aria-hidden="true" className="mt-0.5 shrink-0" size={16} />
        <span>{getErrorMessage(errorKind, t)}</span>
      </div>
    );
  }
  return null;
}

export default function EmployeeIdentityPreflightPanel({
  candidates,
  canRehire,
  conflictMessage,
  errorKind,
  hasStagingLog,
  isAssigningStaging,
  onAcknowledgeSoft,
  onAssignStagingCandidate,
  onCancelReuse,
  onRetry,
  onSelectReuse,
  selectedReuseCandidate,
  softAcknowledged,
  status,
  t,
}: PreflightPanelProps) {
  if (status === "idle" && !conflictMessage && !selectedReuseCandidate) {
    return null;
  }

  return (
    <section
      aria-labelledby="identity-preflight-heading"
      aria-live="polite"
      className="space-y-4 rounded-2xl border border-slate-200/80 bg-slate-50/70 p-5 dark:border-slate-800 dark:bg-slate-900/60"
      data-testid="identity-preflight-panel"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Typography className="text-sm font-bold uppercase tracking-wider text-slate-700 dark:text-slate-200" id="identity-preflight-heading" variant="h2">
          {t("employees.preflight.title", { defaultValue: "Kiểm tra trùng hồ sơ nhân viên" })}
        </Typography>
        {status === "error" || status === "stale" ? (
          <Button data-testid="identity-preflight-retry-btn" onClick={onRetry} size="sm" type="button" variant="outline">
            <RefreshCw aria-hidden="true" size={14} />
            {t("employees.preflight.retry", { defaultValue: "Kiểm tra lại" })}
          </Button>
        ) : null}
      </div>

      {conflictMessage ? (
        <div className="flex items-start gap-3 rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-200" data-testid="identity-preflight-conflict" role="alert">
          <AlertCircle aria-hidden="true" className="mt-0.5 shrink-0" size={18} />
          <Typography className="text-sm text-inherit" variant="p">{conflictMessage}</Typography>
        </div>
      ) : null}

      {selectedReuseCandidate ? (
        <div className="flex flex-col gap-3 rounded-xl border border-primary-200 bg-primary-50/80 p-4 text-sm text-primary-900 dark:border-primary-800/60 dark:bg-primary-950/40 dark:text-primary-100 sm:flex-row sm:items-center sm:justify-between" data-testid="identity-preflight-reuse-selected" role="status">
          <div>
            <Typography className="text-sm font-semibold text-inherit" variant="p">
              {t("employees.preflight.reuse_mode_title", {
                defaultValue: "Đang tái sử dụng hồ sơ: {{name}} ({{code}})",
                name: selectedReuseCandidate.display_name,
                code: selectedReuseCandidate.employee_code,
              })}
            </Typography>
            <Typography className="mt-0.5 text-xs text-inherit opacity-90" variant="p">
              {t("employees.preflight.reuse_mode_hint", {
                defaultValue: "Lưu sẽ giữ nguyên mã và hồ sơ nhân viên, chỉ tạo giai đoạn công tác mới.",
              })}
            </Typography>
          </div>
          <Button data-testid="cancel-reuse-btn" onClick={onCancelReuse} size="sm" type="button" variant="outline">
            {t("employees.preflight.cancel_reuse", { defaultValue: "Hủy dùng lại" })}
          </Button>
        </div>
      ) : null}

      <PreflightStatusBanner errorKind={errorKind} status={status} t={t} />

      <PreflightMatches {...{ candidates, canRehire, hasStagingLog, isAssigningStaging, onAcknowledgeSoft, onAssignStagingCandidate, onSelectReuse, selectedReuseCandidate, softAcknowledged, status, t }} />
    </section>
  );
}

function PreflightMatches({ candidates, canRehire, hasStagingLog, isAssigningStaging, onAcknowledgeSoft, onAssignStagingCandidate, onSelectReuse, selectedReuseCandidate, softAcknowledged, status, t }: Pick<PreflightPanelProps, "candidates" | "canRehire" | "hasStagingLog" | "isAssigningStaging" | "onAcknowledgeSoft" | "onAssignStagingCandidate" | "onSelectReuse" | "selectedReuseCandidate" | "softAcknowledged" | "status" | "t">) {
  return (
    <>
      {status === "hard" ? (
        <div className="space-y-3" data-testid="identity-preflight-hard" role="alert">
          <div className="flex items-start gap-2.5 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-200">
            <ShieldAlert aria-hidden="true" className="mt-0.5 shrink-0" size={18} />
            <Typography className="text-sm text-inherit" variant="p">
              {t("employees.preflight.hard_warning", {
                defaultValue: "Phát hiện hồ sơ trùng định danh chính xác. Không thể tạo mới trùng lặp — hãy chọn dùng lại hồ sơ hiện có hoặc chỉnh lại thông tin.",
              })}
            </Typography>
          </div>
          <CandidateList
            candidates={candidates}
            canRehire={canRehire}
            hasStagingLog={hasStagingLog}
            isAssigningStaging={isAssigningStaging}
            onAssignStagingCandidate={onAssignStagingCandidate}
            onSelectReuse={onSelectReuse}
            selectedId={selectedReuseCandidate?.employee_id}
            t={t}
          />
        </div>
      ) : null}

      {status === "soft" ? (
        <div className="space-y-3" data-testid="identity-preflight-soft" role="status">
          <div className="flex flex-col gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex items-start gap-2.5">
              <AlertTriangle aria-hidden="true" className="mt-0.5 shrink-0" size={18} />
              <Typography className="text-sm text-inherit" variant="p">
                {t("employees.preflight.soft_warning", {
                  defaultValue: "Có hồ sơ gần giống cần đối chiếu. Hệ thống không tự động gộp — vui lòng kiểm tra trước khi tiếp tục.",
                })}
              </Typography>
            </div>
            {selectedReuseCandidate ? null : (
              <Button aria-pressed={softAcknowledged} data-testid="soft-match-ack-btn" onClick={onAcknowledgeSoft} size="sm" type="button" variant={softAcknowledged ? "secondary" : "outline"}>
                {softAcknowledged
                  ? t("employees.preflight.soft_acknowledged", { defaultValue: "Đã xác nhận khác người — tiếp tục tạo mới" })
                  : t("employees.preflight.not_this_person", { defaultValue: "Không phải người này — tiếp tục tạo mới" })}
              </Button>
            )}
          </div>
          <CandidateList
            candidates={candidates}
            canRehire={canRehire}
            hasStagingLog={hasStagingLog}
            isAssigningStaging={isAssigningStaging}
            onAssignStagingCandidate={onAssignStagingCandidate}
            onSelectReuse={onSelectReuse}
            selectedId={selectedReuseCandidate?.employee_id}
            t={t}
          />
        </div>
      ) : null}
    </>
  );
}
