import { AlertTriangle, CheckCircle2, FileSearch, History, RefreshCw, Send, ShieldCheck } from "lucide-react";
import { useTranslation } from "react-i18next";

import type { EmployeeSchedule, ScheduleHistoryResponse } from "@/lib/api";

import Button from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { Skeleton } from "@/components/ui/skeleton";
import StatusBadge from "@/components/ui/status-badge";
import { Typography } from "@/components/ui/typography";

import { getScheduleLifecycleCellState } from "./roster/roster-utils";
import { JsonPreview } from "./schedule-lifecycle-json-preview";
import { safeErrorMessage } from "./schedule-lifecycle-shared";
import { useScheduleLifecycle } from "./use-schedule-lifecycle";

export { BatchSchedulePublishBar } from "./batch-schedule-publish-bar";

interface ScheduleLifecyclePanelProps {
  employeeSchedule?: EmployeeSchedule;
  error?: Error | null;
  isError?: boolean;
  isLoading?: boolean;
  weekDays: Date[];
}

function lifecycleStatus(status: string | null | undefined): "success" | "warning" | "danger" | "info" | "neutral" {
  switch (status) {
    case "published": return "success";
    case "superseded": return "warning";
    case "missing": return "danger";
    case "closed": return "info";
    case "explicit_off": return "neutral";
    default: return "warning";
  }
}

function LifecycleStatusList({ schedule, t }: { schedule: EmployeeSchedule; t: (key: string) => string }) {
  if (schedule.schedules.length === 0) {
    return <Typography className="m-0 text-sm text-slate-500 dark:text-slate-400">{t("scheduleLifecycle.empty")}</Typography>;
  }

  return (
    <ul aria-label={t("scheduleLifecycle.statusesLabel")} className="grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
      {schedule.schedules.map((day) => {
        const resolvedState = getScheduleLifecycleCellState([day]);
        return (
          <li className="flex items-center justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 dark:border-slate-700 dark:bg-slate-800/60" key={day.date}>
            <span className="font-mono text-xs text-slate-600 dark:text-slate-300">{day.date}</span>
            <StatusBadge variant={lifecycleStatus(resolvedState)}>
              {t(`scheduleLifecycle.states.${resolvedState}`)}
            </StatusBadge>
          </li>
        );
      })}
    </ul>
  );
}

function LifecycleHistory({ history, t }: { history: ScheduleHistoryResponse | null; t: (key: string) => string }) {
  return (history ? <div aria-live="polite" className="space-y-3"><Typography className="m-0 text-sm font-bold text-slate-700 dark:text-slate-200" variant="h3">{t("scheduleLifecycle.history")}</Typography>{history.data.length === 0 ? <Typography className="m-0 text-sm text-slate-500">{t("scheduleLifecycle.noHistory")}</Typography> : history.data.map((entry) => <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 p-3 dark:border-slate-700" key={entry.revision_id}><span className="font-mono text-xs">{entry.business_date} · r{entry.revision_number}</span><StatusBadge variant={lifecycleStatus(entry.state)}>{t(`scheduleLifecycle.states.${entry.state}`)}</StatusBadge><span className="text-xs text-slate-500">{entry.reason || t("scheduleLifecycle.noReason")}</span></div>)}</div> : null);
}

export function ScheduleLifecyclePanel({ employeeSchedule, isError = false, isLoading = false, weekDays }: ScheduleLifecyclePanelProps) {
  const { t } = useTranslation();
  if (isLoading) {
    return <section aria-busy="true" aria-labelledby="schedule-lifecycle-title" className="space-y-4 rounded-[28px] border border-slate-200 bg-white p-5 shadow-sm dark:border-slate-700 dark:bg-slate-900"><Typography id="schedule-lifecycle-title" variant="h2">{t("scheduleLifecycle.title")}</Typography><Skeleton className="h-5 w-1/2" /><Skeleton className="h-16 w-full" /></section>;
  }
  if (isError) {
    return <section aria-labelledby="schedule-lifecycle-title" className="space-y-4 rounded-[28px] border border-rose-200 bg-rose-50 p-5 dark:border-rose-900 dark:bg-rose-950/30"><Typography id="schedule-lifecycle-title" variant="h2">{t("scheduleLifecycle.title")}</Typography><Typography role="alert">{t("scheduleLifecycle.requestFailed")}</Typography></section>;
  }
  if (!employeeSchedule) {
    return <section aria-labelledby="schedule-lifecycle-title" className="space-y-4 rounded-[28px] border border-slate-200 bg-white p-5 shadow-sm dark:border-slate-700 dark:bg-slate-900"><Typography id="schedule-lifecycle-title" variant="h2">{t("scheduleLifecycle.title")}</Typography><Typography>{t("scheduleLifecycle.empty")}</Typography></section>;
  }
  return <ScheduleLifecycleReady employeeSchedule={employeeSchedule} weekDays={weekDays} />;
}

function LifecycleReviewActions({ state }: { state: ReturnType<typeof useScheduleLifecycle> }) {
  const { evidenceMutation, historyMutation, replanPreviewMutation, replacement, selectedRevision, selectedSchedule, t } = state;
  return (
    <div className="flex flex-wrap gap-2 border-t border-slate-100 pt-4 dark:border-slate-800">
      <Button icon={<History size={15} />} loading={historyMutation.isPending} onClick={() => { historyMutation.mutate(); }} variant="outline">{t("scheduleLifecycle.history")}</Button>
      <Button icon={<FileSearch size={15} />} loading={evidenceMutation.isPending} onClick={() => { evidenceMutation.mutate(); }} variant="outline">{t("scheduleLifecycle.evidence")}</Button>
      <Button disabled={!replacement || !(selectedSchedule?.revision_number ?? selectedRevision?.revision_number)} icon={<RefreshCw size={15} />} loading={replanPreviewMutation.isPending} onClick={() => { replanPreviewMutation.mutate(); }} variant="outline">{t("scheduleLifecycle.replan")}</Button>
    </div>
  );
}

function ScheduleLifecycleReady({ employeeSchedule, weekDays }: { employeeSchedule: EmployeeSchedule; weekDays: Date[] }) {
  const state = useScheduleLifecycle(employeeSchedule, weekDays);
  const { activeError, dateOptions, evidence, history, isBusy,
    preview, previewMutation, publishMutation, reason, replanMutation, replanPreview,
    setEvidence, setReason, setSelectedDate, selectedDate, t } = state;

  return (
    <section aria-labelledby="schedule-lifecycle-title" className="space-y-5 rounded-[28px] border border-slate-200 bg-white p-5 shadow-sm dark:border-slate-700 dark:bg-slate-900">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
        <div>
          <div className="flex items-center gap-2">
            <ShieldCheck className="text-primary-600" size={18} />
            <Typography className="m-0 text-base font-bold text-slate-800 dark:text-slate-100" id="schedule-lifecycle-title" variant="h2">{t("scheduleLifecycle.title")}</Typography>
          </div>
          <Typography className="m-0 mt-1 text-xs text-slate-500 dark:text-slate-400">{t("scheduleLifecycle.subtitle")}</Typography>
        </div>
        <div className="min-w-48">
          <span className="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">{t("scheduleLifecycle.dateLabel")}</span>
          <Combobox
            onChange={(value) => { setSelectedDate(value); setEvidence(null); }}
            options={dateOptions}
            placeholder={t("scheduleLifecycle.dateLabel")}
            searchPlaceholder={t("common.combobox.search")}
            value={selectedDate}
          />
        </div>
      </div>

      <LifecycleStatusList schedule={employeeSchedule} t={t} />

      <div className="grid gap-3 lg:grid-cols-[1fr_auto]">
        <label className="text-xs font-semibold text-slate-600 dark:text-slate-300">
          {t("scheduleLifecycle.reasonLabel")}
          <textarea aria-describedby="schedule-lifecycle-reason-hint" className="mt-1 min-h-20 w-full resize-y rounded-xl border border-slate-300 bg-white p-3 text-sm font-normal outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:border-slate-600 dark:bg-slate-800" maxLength={2000} onChange={(event) => { setReason(event.target.value); }} placeholder={t("scheduleLifecycle.reasonPlaceholder")} value={reason} />
          <span className="mt-1 block font-normal text-slate-500" id="schedule-lifecycle-reason-hint">{t("scheduleLifecycle.reasonHint")}</span>
        </label>
        <div className="flex flex-wrap items-end gap-2">
          <Button icon={<RefreshCw size={15} />} loading={previewMutation.isPending} onClick={() => { previewMutation.mutate(); }} variant="outline">{t("scheduleLifecycle.preview")}</Button>
          <Button disabled={!preview} icon={<Send size={15} />} loading={publishMutation.isPending} onClick={() => { publishMutation.mutate(); }}>{t("scheduleLifecycle.publish")}</Button>
        </div>
      </div>

      {preview ? <div className="space-y-2 rounded-xl border border-blue-200 bg-blue-50 p-3 dark:border-blue-900 dark:bg-blue-950/30"><div className="flex items-center gap-2 text-xs font-semibold text-blue-800 dark:text-blue-200"><CheckCircle2 size={15} />{t("scheduleLifecycle.provisionalNotice")} <StatusBadge variant="info">{t("scheduleLifecycle.states.provisional")}</StatusBadge></div><JsonPreview value={preview.data} /></div> : null}

      <LifecycleReviewActions state={state} />

      <LifecycleHistory history={history} t={t} />
      {evidence ? <div aria-live="polite" className="space-y-3"><Typography className="m-0 text-sm font-bold text-slate-700 dark:text-slate-200" variant="h3">{t("scheduleLifecycle.evidence")}</Typography><div className="grid gap-2 text-xs text-slate-600 dark:text-slate-300 sm:grid-cols-3"><span>{t("scheduleLifecycle.revisions")}: {evidence.revisions.length}</span><span>{t("scheduleLifecycle.segments")}: {evidence.segments.length}</span><span>{t("scheduleLifecycle.closures")}: {evidence.closure_days.length}</span></div><JsonPreview value={{ diff_chain: evidence.diff_chain, audit_actions: evidence.audit_actions, events: evidence.events }} /></div> : null}
      {replanPreview ? <div className="space-y-3 rounded-xl border border-amber-200 bg-amber-50 p-3 dark:border-amber-900 dark:bg-amber-950/30"><div className="flex items-center gap-2 text-xs font-semibold text-amber-800 dark:text-amber-200"><AlertTriangle size={15} />{t("scheduleLifecycle.diffNotice")}</div><JsonPreview value={replanPreview.diff} /><Button disabled={reason.trim().length === 0} loading={replanMutation.isPending} onClick={() => { replanMutation.mutate(); }}>{t("scheduleLifecycle.confirmReplan")}</Button></div> : null}
      {activeError ? <Typography className="m-0 rounded-xl border border-rose-200 bg-rose-50 p-3 text-sm text-rose-700 dark:border-rose-900 dark:bg-rose-950/30 dark:text-rose-200" role="alert">{t(safeErrorMessage(activeError))}</Typography> : null}
      {isBusy && !preview && !history && !evidence ? <div aria-label={t("common.loading")} className="space-y-2"><Skeleton className="h-4 w-1/2" /><Skeleton className="h-16 w-full" /></div> : null}
    </section>
  );
}
