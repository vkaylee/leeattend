import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, RefreshCw, Send } from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";

import type { EmployeeSchedule, SchedulePreviewResponse } from "@/lib/api";

import Button from "@/components/ui/button";
import StatusBadge from "@/components/ui/status-badge";
import { Typography } from "@/components/ui/typography";
import { useOrganization } from "@/hooks/use-organization";
import { previewSchedules, publishRotatingSchedules } from "@/lib/api";
import { createQueryKey } from "@/lib/query-keys";
import { generateUUID } from "@/utils/uuid";

import { JsonPreview } from "./schedule-lifecycle-json-preview";
import { formatDate, safeErrorMessage } from "./schedule-lifecycle-shared";

interface BatchSchedulePublishBarProps {
  days: Date[];
  schedules: Pick<EmployeeSchedule, "employment_id" | "schedules">[];
}

function useBatchSchedulePublish({ days, schedules }: BatchSchedulePublishBarProps) {
  const { t } = useTranslation();
  const { organization } = useOrganization();
  const queryClient = useQueryClient();
  const [reason, setReason] = useState("");
  const [previewState, setPreviewState] = useState<{
    idempotencyKey: string;
    preview: SchedulePreviewResponse;
    scopeKey: string;
  } | null>(null);

  const targetEmployments = useMemo(
    () => schedules.filter((row) => Boolean(row.employment_id)),
    [schedules],
  );
  const dateRange = useMemo(
    () =>
      days.length > 0
        ? { start: formatDate(days[0]), end: formatDate(days[days.length - 1]) }
        : { start: "", end: "" },
    [days],
  );
  const resolvedTimezone = useMemo(
    () =>
      targetEmployments.flatMap((row) => row.schedules).find((day) => day.timezone)?.timezone ??
      organization?.timezone ??
      "UTC",
    [organization?.timezone, targetEmployments],
  );
  const expectedRevisions = useMemo(() => {
    const entries: [string, number][] = [];
    for (const row of targetEmployments) {
      const byDate = new Map(row.schedules.map((day) => [day.date, day]));
      for (const day of days) {
        const date = formatDate(day);
        entries.push([`${row.employment_id}:${date}`, byDate.get(date)?.revision_number ?? 0]);
      }
    }
    return Object.fromEntries(entries);
  }, [days, targetEmployments]);
  const employmentIds = useMemo(
    () => targetEmployments.map((row) => row.employment_id),
    [targetEmployments],
  );
  const effectiveReason = reason.trim() || t("scheduleLifecycle.publish");
  const scopeKey = useMemo(
    () => JSON.stringify([employmentIds, dateRange.start, dateRange.end, resolvedTimezone, effectiveReason, expectedRevisions]),
    [dateRange.end, dateRange.start, effectiveReason, employmentIds, expectedRevisions, resolvedTimezone],
  );
  const activePreview = previewState?.scopeKey === scopeKey ? previewState : null;
  const preview = activePreview?.preview ?? null;

  const previewMutation = useMutation({
    mutationFn: () =>
      previewSchedules({
        employment_ids: employmentIds,
        start_date: dateRange.start,
        end_date: dateRange.end,
        timezone: resolvedTimezone,
        mode: "rotating",
        approval_instance_id: null,
        reason: effectiveReason,
        retroactive: false,
        expected_revisions: expectedRevisions,
      }),
    onSuccess: ({ data }) => {
      setPreviewState({ idempotencyKey: generateUUID(), preview: data, scopeKey });
    },
  });

  const publishMutation = useMutation({
    mutationFn: () => {
      if (!activePreview) throw new Error("scheduleLifecycle.previewRequired");
      return publishRotatingSchedules(
        {
          employment_ids: employmentIds,
          start_date: dateRange.start,
          end_date: dateRange.end,
          timezone: resolvedTimezone,
          approval_instance_id: null,
          preview_id: activePreview.preview.preview_id,
          preview_hash: activePreview.preview.preview_hash,
          reason: effectiveReason,
          retroactive: false,
          expected_revisions: expectedRevisions,
        },
        activePreview.idempotencyKey,
      );
    },
    onSuccess: () => {
      setPreviewState(null);
      void queryClient.invalidateQueries({ queryKey: createQueryKey("schedules") });
    },
  });

  return { dateRange, employmentIds, preview, previewMutation, publishMutation, reason, setReason, t };
}

export function BatchSchedulePublishBar(props: BatchSchedulePublishBarProps) {
  const { dateRange, employmentIds, preview, previewMutation, publishMutation, reason, setReason, t } = useBatchSchedulePublish(props);
  if (employmentIds.length === 0 || !dateRange.start) return null;
  const activeError = previewMutation.isError
    ? previewMutation.error
    : publishMutation.isError
      ? publishMutation.error
      : null;

  return (
    <section aria-label={t("scheduleLifecycle.title")} className="space-y-3 rounded-[24px] border border-slate-200 bg-white p-4 shadow-sm dark:border-slate-700 dark:bg-slate-900">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <label className="flex-1 text-xs font-semibold text-slate-600 dark:text-slate-300">
          {t("scheduleLifecycle.reasonLabel")}
          <input
            className="mt-1 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm font-normal outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:border-slate-600 dark:bg-slate-800"
            maxLength={2000}
            onChange={(event) => {
              setReason(event.target.value);
            }}
            placeholder={t("scheduleLifecycle.reasonPlaceholder")}
            type="text"
            value={reason}
          />
        </label>
        <div className="flex flex-wrap gap-2">
          <Button icon={<RefreshCw size={15} />} loading={previewMutation.isPending} onClick={() => { previewMutation.mutate(); }} variant="outline">
            {t("scheduleLifecycle.preview")}
          </Button>
          <Button disabled={!preview} icon={<Send size={15} />} loading={publishMutation.isPending} onClick={() => { publishMutation.mutate(); }}>
            {t("scheduleLifecycle.publish")}
          </Button>
        </div>
      </div>
      {preview ? (
        <div className="space-y-2 rounded-xl border border-blue-200 bg-blue-50 p-3 dark:border-blue-900 dark:bg-blue-950/30">
          <div className="flex items-center gap-2 text-xs font-semibold text-blue-800 dark:text-blue-200">
            <CheckCircle2 size={15} />
            {t("scheduleLifecycle.provisionalNotice")}
            <StatusBadge variant="info">{t("scheduleLifecycle.states.provisional")}</StatusBadge>
          </div>
          <JsonPreview value={preview.data} />
        </div>
      ) : null}
      {activeError ? (
        <Typography className="m-0 rounded-xl border border-rose-200 bg-rose-50 p-3 text-sm text-rose-700 dark:border-rose-900 dark:bg-rose-950/30 dark:text-rose-200" role="alert">
          {t(safeErrorMessage(activeError))}
        </Typography>
      ) : null}
    </section>
  );
}
