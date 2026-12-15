import { Clock } from "lucide-react";
import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";
import { useShiftPreview } from "@/pages/shifts/hooks/use-shift-preview";

import type { ShiftTimelinePreviewProps } from "./shift-timeline-preview/types";

import { MetricsGrid } from "./shift-timeline-preview/metrics-grid";
import { ShiftDetailsList } from "./shift-timeline-preview/shift-details-list";

export { TimelineBar } from "./shift-timeline-preview/timeline-bar";
export { ShiftDetailsList } from "./shift-timeline-preview/shift-details-list";
export { MetricsGrid } from "./shift-timeline-preview/metrics-grid";
export type { IntervalPreviewData, ShiftTimelinePreviewProps } from "./shift-timeline-preview/types";

export function ShiftTimelinePreview({ intervals }: ShiftTimelinePreviewProps) {
  const { t } = useTranslation();
  const preview = useShiftPreview(intervals);
  return (
    <section aria-busy={preview.status === "loading"} aria-label={t("shifts.modal.preview_title")} className="bg-slate-50 dark:bg-slate-800 p-8 rounded-[32px] border border-slate-100 dark:border-slate-700/80 space-y-6">
      <div className="flex items-center gap-2">
        <Clock aria-hidden="true" className="text-primary-500" size={16} />
        <span className="text-xs font-bold text-slate-700 dark:text-slate-200 uppercase tracking-widest">
          {t("shifts.modal.preview_title", "Tóm tắt ca làm việc")}
        </span>
      </div>
      <div aria-live="polite">
        {preview.data ? (
          <>
            <MetricsGrid
              expectedPunches={preview.data.expected_punches}
              t={t}
              totalBreakMinutes={preview.data.total_break_minutes}
              totalDurationMinutes={preview.data.total_duration_minutes}
              totalWorkMinutes={preview.data.total_work_minutes}
            />
            {preview.data.total_work_minutes === null ? <Typography className="mt-3 text-sm text-slate-500 dark:text-slate-400" variant="p">{t("shifts.modal.preview_actual_pending")}</Typography> : null}
          </>
        ) : (
          <Typography className="text-sm text-slate-500 dark:text-slate-400" role={preview.status === "error" ? "alert" : "status"} variant="p">
            {t(`shifts.modal.preview_${preview.status}`)}
          </Typography>
        )}
      </div>
      {preview.status === "error" ? <Button onClick={preview.retry} type="button" variant="outline">{t("common.retry", "Thử lại")}</Button> : null}
      <ShiftDetailsList intervals={intervals} t={t} />
    </section>
  );
}
