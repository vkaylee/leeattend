import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import type { IntervalPreviewData } from "@/components/shifts/shift-timeline-preview/types";

import { useDebounce } from "@/hooks/use-debounce";
import { ApiError } from "@/lib/api/errors";
import { previewShift, type ShiftPreviewRequest } from "@/lib/api/shifts";
import { createQueryKey } from "@/lib/query-keys";

const PREVIEW_DELAY_MS = 300;

export function toShiftPreviewRequest(intervals: IntervalPreviewData[]): ShiftPreviewRequest {
  const padTime = (value: string) => value.length === 5 ? `${value}:00` : value;
  return { intervals: intervals.map(interval => ({
    start_time: padTime(interval.startTime),
    end_time: padTime(interval.endTime),
    start_day_offset: interval.startDayOffset ?? 0,
    end_day_offset: interval.endDayOffset ?? (interval.startTime > interval.endTime ? 1 : 0),
    break_duration_minutes: interval.isFixedBreak ? 0 : interval.breakDuration,
    break_start: interval.isFixedBreak && interval.breakStart ? padTime(interval.breakStart) : null,
    break_end: interval.isFixedBreak && interval.breakEnd ? padTime(interval.breakEnd) : null,
    break_punch_mode: interval.breakPunchMode ?? "none",
  })) };
}

function previewStatus(complete: boolean, current: boolean, pending: boolean, error: unknown) {
  if (!complete) return "incomplete";
  if (!current || pending) return "loading";
  if (error instanceof ApiError && error.isValidation) return "invalid";
  return error ? "error" : "success";
}

export function useShiftPreview(intervals: IntervalPreviewData[]) {
  const serialized = JSON.stringify(toShiftPreviewRequest(intervals));
  const debounced = useDebounce(serialized, PREVIEW_DELAY_MS);
  const [ready, setReady] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => { setReady(true); }, PREVIEW_DELAY_MS);
    return () => { clearTimeout(timer); };
  }, []);
  const current = ready && debounced === serialized;
  const complete = intervals.length > 0 && intervals.every(interval => Boolean(
    interval.startTime && interval.endTime
    && (!interval.isFixedBreak || (interval.breakStart && interval.breakEnd)),
  ));
  const query = useQuery({
    queryKey: createQueryKey("shift-draft-preview", serialized),
    enabled: complete && current,
    queryFn: async ({ signal }) => {
      const request = JSON.parse(serialized) as ShiftPreviewRequest;
      return previewShift(request, signal);
    },
    retry: false,
    staleTime: 0,
    gcTime: 0,
    refetchOnWindowFocus: false,
    meta: { suppressErrorToast: true },
  });
  const status = previewStatus(complete, current, query.isPending || query.isFetching, query.error);
  return {
    data: status === "success" ? query.data : undefined,
    status,
    retry: () => { void query.refetch(); },
  };
}
