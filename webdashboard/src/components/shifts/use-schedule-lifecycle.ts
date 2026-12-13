import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";

import type { EmployeeSchedule, ScheduleEvidenceResponse, ScheduleHistoryResponse, SchedulePreviewResponse, ScheduleReplanPreviewResponse } from "@/lib/api";

import { useOrganization } from "@/hooks/use-organization";
import { commitScheduleReplan, fetchScheduleEvidence, fetchScheduleHistory, previewScheduleReplan, previewSchedules, publishRotatingSchedules } from "@/lib/api";
import { createQueryKey } from "@/lib/query-keys";
import { generateUUID } from "@/utils/uuid";

import { formatDate } from "./schedule-lifecycle-shared";

function formatLocalClock(timestamp: string, timeZone: string): string {
  if (/^\d{2}:\d{2}(:\d{2})?$/.test(timestamp)) return timestamp.slice(0, 5);
  const parsed = new Date(timestamp);
  if (Number.isNaN(parsed.getTime())) return timestamp;
  return new Intl.DateTimeFormat("en-GB", { hour: "2-digit", hour12: false, minute: "2-digit", timeZone }).format(parsed);
}

function getReplanIntervals(segment: ScheduleEvidenceResponse["segments"][number], timezone: string) {
  return segment.scheduled_start_at && segment.scheduled_end_at
    ? [{
        sort_order: 0,
        start: formatLocalClock(segment.scheduled_start_at, timezone),
        end: formatLocalClock(segment.scheduled_end_at, timezone),
        breaks: [],
      }]
    : [];
}

function getReplanReplacement(evidence: ScheduleEvidenceResponse | null, resolvedTimezone: string) {
  const selectedRevision = evidence?.revisions.find((revision) => revision.state === "published") ?? evidence?.revisions.at(-1);
  const selectedSegment = evidence?.segments.find((segment) => segment.schedule_revision_id === selectedRevision?.revision_id) ?? evidence?.segments.at(-1);
  const replacement = selectedSegment?.selected_shift_version_id
    ? {
        status: "work" as const,
        source: "manual",
        shift_version_id: selectedSegment.selected_shift_version_id,
        intervals: getReplanIntervals(selectedSegment, resolvedTimezone),
      }
    : null;
  return { selectedRevision, replacement };
}

function getActivePreview<T extends { scopeKey: string }>(state: T | null, scopeKey: string): T | null {
  return state?.scopeKey === scopeKey ? state : null;
}

function getExpectedRevisions(employeeSchedule: EmployeeSchedule, weekDays: Date[]) {
  const scheduleByDate = new Map(employeeSchedule.schedules.map((day) => [day.date, day]));
  return Object.fromEntries(weekDays.map((day) => {
    const date = formatDate(day);
    return [`${employeeSchedule.employment_id}:${date}`, scheduleByDate.get(date)?.revision_number ?? 0];
  }));
}

function deriveLifecycleScope({ employeeSchedule, weekDays, dateRange, timezone, reason, previewState, replanState, evidence, selectedDate, previewLabel }: LifecycleScopeInput) {
  const scheduleByDate = new Map(employeeSchedule.schedules.map((day) => [day.date, day]));
  const expectedRevisions = getExpectedRevisions(employeeSchedule, weekDays);
  const dateOptions = weekDays.map((day) => {
    const date = formatDate(day);
    return { label: date, value: date };
  });
  const resolvedTimezone = employeeSchedule.schedules.find((day) => day.timezone)?.timezone ?? timezone ?? "UTC";
  const effectiveReason = reason.trim() || previewLabel;
  const publishScopeKey = JSON.stringify([employeeSchedule.employment_id, dateRange.start, dateRange.end, resolvedTimezone, effectiveReason, expectedRevisions]);
  const activePreview = getActivePreview(previewState, publishScopeKey);
  const selectedSchedule = scheduleByDate.get(selectedDate);
  const { selectedRevision, replacement } = getReplanReplacement(evidence, resolvedTimezone);
  const replanScopeKey = JSON.stringify([employeeSchedule.employment_id, selectedDate, selectedRevision?.revision_number ?? 0, reason.trim(), replacement]);
  const activeReplan = getActivePreview(replanState, replanScopeKey);

  return { expectedRevisions, dateOptions, resolvedTimezone, effectiveReason, publishScopeKey,
    activePreview, selectedSchedule, selectedRevision, replacement, replanScopeKey,
    activeReplan };
}

interface LifecycleScopeInput {
  dateRange: { start: string; end: string };
  employeeSchedule: EmployeeSchedule;
  evidence: ScheduleEvidenceResponse | null;
  previewLabel: string;
  previewState: { idempotencyKey: string; preview: SchedulePreviewResponse; scopeKey: string } | null;
  reason: string;
  replanState: { idempotencyKey: string; preview: ScheduleReplanPreviewResponse; scopeKey: string } | null;
  selectedDate: string;
  timezone: string | undefined;
  weekDays: Date[];
}

export function useScheduleLifecycle(employeeSchedule: EmployeeSchedule, weekDays: Date[]) {
  const { t } = useTranslation();
  const { organization } = useOrganization();
  const queryClient = useQueryClient();
  const [reason, setReason] = useState("");
  const [selectedDate, setSelectedDate] = useState(employeeSchedule.schedules[0]?.date ?? formatDate(weekDays[0]));
  const [previewState, setPreviewState] = useState<{
    idempotencyKey: string;
    preview: SchedulePreviewResponse;
    scopeKey: string;
  } | null>(null);
  const [replanState, setReplanState] = useState<{
    idempotencyKey: string;
    preview: ScheduleReplanPreviewResponse;
    scopeKey: string;
  } | null>(null);
  const [history, setHistory] = useState<ScheduleHistoryResponse | null>(null);
  const [evidence, setEvidence] = useState<ScheduleEvidenceResponse | null>(null);

  const dateRange = useMemo(() => ({ start: formatDate(weekDays[0]), end: formatDate(weekDays[weekDays.length - 1]) }), [weekDays]);
  const { expectedRevisions, dateOptions, resolvedTimezone, effectiveReason, publishScopeKey,
    activePreview, selectedSchedule, selectedRevision, replacement, replanScopeKey,
    activeReplan } = deriveLifecycleScope({ employeeSchedule, weekDays, dateRange,
      timezone: organization?.timezone, reason, previewState, replanState, evidence, selectedDate,
      previewLabel: t("scheduleLifecycle.preview") });
  const preview = activePreview?.preview ?? null;
  const replanPreview = activeReplan?.preview ?? null;

  const previewMutation = useMutation({
    mutationFn: () => previewSchedules({
      employment_ids: [employeeSchedule.employment_id],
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
      setPreviewState({ idempotencyKey: generateUUID(), preview: data, scopeKey: publishScopeKey });
    },
  });
  const publishMutation = useMutation({
    mutationFn: () => {
      if (!activePreview) throw new Error("scheduleLifecycle.previewRequired");
      return publishRotatingSchedules({
        employment_ids: [employeeSchedule.employment_id],
        start_date: dateRange.start,
        end_date: dateRange.end,
        timezone: resolvedTimezone,
        approval_instance_id: null,
        preview_id: activePreview.preview.preview_id,
        preview_hash: activePreview.preview.preview_hash,
        reason: effectiveReason,
        retroactive: false,
        expected_revisions: expectedRevisions,
      }, activePreview.idempotencyKey);
    },
    onSuccess: () => {
      setPreviewState(null);
      void queryClient.invalidateQueries({ queryKey: createQueryKey("schedules") });
    },
  });
  const historyMutation = useMutation({
    mutationFn: () => fetchScheduleHistory({ employment_id: employeeSchedule.employment_id, start_date: dateRange.start, end_date: dateRange.end }),
    onSuccess: ({ data }) => { setHistory(data); },
  });
  const evidenceMutation = useMutation({
    mutationFn: () => fetchScheduleEvidence(employeeSchedule.employment_id, selectedDate),
    onSuccess: ({ data }) => { setEvidence(data); },
  });
  const replanPreviewMutation = useMutation({
    mutationFn: () => {
      if (!selectedRevision || !replacement) throw new Error("scheduleLifecycle.evidenceRequired");
      return previewScheduleReplan(employeeSchedule.employment_id, selectedDate, {
        expected_revision: selectedRevision.revision_number,
        reason: reason.trim(),
        replacement,
      });
    },
    onSuccess: ({ data }) => {
      setReplanState({ idempotencyKey: generateUUID(), preview: data, scopeKey: replanScopeKey });
    },
  });
  const replanMutation = useMutation({
    mutationFn: () => {
      if (!activeReplan || !selectedRevision || !replacement) throw new Error("scheduleLifecycle.replanPreviewRequired");
      return commitScheduleReplan(employeeSchedule.employment_id, selectedDate, {
        expected_revision: selectedRevision.revision_number,
        reason: reason.trim(),
        replacement,
        preview_id: activeReplan.preview.preview_id,
        preview_hash: activeReplan.preview.preview_hash,
        confirm_diff_hash: activeReplan.preview.diff_hash,
      }, activeReplan.idempotencyKey);
    },
    onSuccess: () => {
      setReplanState(null);
      void queryClient.invalidateQueries({ queryKey: createQueryKey("schedules") });
    },
  });
  const activeError = [previewMutation, publishMutation, historyMutation, evidenceMutation, replanPreviewMutation, replanMutation].find((mutation) => mutation.isError)?.error;
  const isBusy = [previewMutation, publishMutation, historyMutation, evidenceMutation, replanPreviewMutation, replanMutation].some((mutation) => mutation.isPending);

  return { activeError, dateOptions, evidence, evidenceMutation, history, historyMutation, isBusy,
    preview, previewMutation, publishMutation, reason, replanMutation, replanPreview,
    replanPreviewMutation, replacement, selectedDate, selectedRevision, selectedSchedule,
    setEvidence, setReason, setSelectedDate, t };
}
