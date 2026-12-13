import { Info } from "lucide-react";
import React from "react";
import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";

import type { IntervalDraft } from "../hooks/use-shift-editor";

import IntervalDraftEditor from "./interval-draft-editor";

interface IntervalEditorCardProps {
  intervalDrafts: IntervalDraft[];
  onAddInterval: () => void;
  onRemoveInterval: (key: string) => void;
  onUpdateInterval: (key: string, patch: Partial<IntervalDraft>) => void;
}

export function IntervalEditorCard({
  intervalDrafts,
  onAddInterval,
  onRemoveInterval,
  onUpdateInterval,
}: IntervalEditorCardProps) {
  const { t } = useTranslation();

  return (
    <section aria-labelledby="shift-work-periods-title" className="bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 rounded-2xl sm:rounded-[2.5rem] p-5 sm:p-10 shadow-sm space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-slate-50 dark:border-slate-800/80 pb-4">
        <div>
          <Typography
            className="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-[0.2em]"
            id="shift-work-periods-title"
            variant="h3"
          >
            {t("work_segments.intervals.title", "Giờ làm việc")}
          </Typography>
          <Typography className="mt-2 text-sm leading-5 text-slate-500 dark:text-slate-400 max-w-xl [&:not(:first-child)]:mt-2" variant="p">
            {t(
              "work_segments.intervals.helper",
              "Một khoảng làm việc là thời gian làm việc liên tục. Ví dụ, 07:30–16:30 là một khoảng, kể cả khi có nghỉ giữa ca.",
            )}
          </Typography>
        </div>
      </div>

      {intervalDrafts.length === 0 ? (
        <div className="text-center py-8 text-slate-400 dark:text-slate-500 text-sm italic">
          <Info aria-hidden="true" className="mx-auto mb-2 opacity-40" size={24} />
          {t(
            "work_segments.intervals.no_intervals",
            "Chưa có khoảng làm việc. Hãy thêm ít nhất một khoảng.",
          )}
        </div>
      ) : (
        <div className="space-y-6">
          {intervalDrafts.map((iv, idx) => (
            <IntervalDraftEditor
              index={idx}
              interval={iv}
              key={iv.key}
              onRemove={onRemoveInterval}
              onUpdate={onUpdateInterval}
              showRemove={intervalDrafts.length > 1}
            />
          ))}
        </div>
      )}

      <div className="flex flex-col items-start gap-3 border-t border-slate-100 dark:border-slate-800 pt-4">
        <Button
          className="text-xs min-h-11"
          onClick={onAddInterval}
          size="sm"
          type="button"
          variant="outline"
        >
          + {t("work_segments.intervals.add_interval", "Add work period")}
        </Button>
        <Typography className="text-xs leading-4 text-slate-500 dark:text-slate-400 [&:not(:first-child)]:mt-0" variant="p">
          {t(
            "work_segments.intervals.split_help",
            "Add another period only when work is separated, for example 07:30–11:30 and 13:00–17:00.",
          )}
        </Typography>
      </div>
    </section>
  );
}
