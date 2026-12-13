import { Clock, Trash2 } from "lucide-react";
import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";
import { useCalendarPreview } from "@/hooks/use-calendar-preview";
import { useWorkingPatternForm } from "@/hooks/use-working-pattern-form";
import { cn } from "@/lib/utils";

export function PatternGridToolbar({ activeViewMode, onClear, patternType, prefillStandard, setActiveViewMode, t }: {
  activeViewMode: ReturnType<typeof useCalendarPreview>["activeViewMode"];
  onClear: () => void;
  patternType: ReturnType<typeof useWorkingPatternForm>["patternType"];
  prefillStandard: ReturnType<typeof useWorkingPatternForm>["prefillStandard"];
  setActiveViewMode: ReturnType<typeof useCalendarPreview>["setActiveViewMode"];
  t: ReturnType<typeof useTranslation>["t"];
}) {
  return (
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-slate-50 dark:border-slate-800 pb-6 mb-6">
            <Typography className="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-[0.2em] flex items-center gap-2.5" variant="h3">
              <Clock className="text-primary-500" size={16} />
              {getGridTitle(activeViewMode, patternType, t)}
            </Typography>
            <div className="flex flex-wrap items-center gap-4">
              {patternType === "rotation" && (
                <div className="flex bg-slate-50 dark:bg-slate-800 p-1.5 rounded-2xl border border-slate-100 dark:border-slate-700/50 shadow-inner">
                  <Button className={cn(
                      "px-4 py-1.5 rounded-xl text-[10px] font-bold uppercase tracking-wider transition-all",
                      activeViewMode === "design"
                        ? "bg-white dark:bg-slate-900 text-primary-600 dark:text-primary-400 shadow-sm border border-slate-100/50 dark:border-slate-700"
                        : "text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-350"
                    )}
                    onClick={() => {
                      setActiveViewMode("design");
                    }}
                    type="button"
                    variant="ghost"
                  >
                    {t("patterns.form.view_mode_design") || "Design"}
                  </Button>
                  <Button className={cn(
                      "px-4 py-1.5 rounded-xl text-[10px] font-bold uppercase tracking-wider transition-all",
                      activeViewMode === "preview"
                        ? "bg-white dark:bg-slate-900 text-primary-600 dark:text-primary-400 shadow-sm border border-slate-100/50 dark:border-slate-700"
                        : "text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-350"
                    )}
                    onClick={() => {
                      setActiveViewMode("preview");
                    }}
                    type="button"
                    variant="ghost"
                  >
                    {t("patterns.form.view_mode_preview") || "Preview"}
                  </Button>
                </div>
              )}

              {activeViewMode === "design" && (
                <div className="flex items-center gap-3">
                  {patternType === "weekly" && (
                    <Button
                      className="text-[9px] text-primary-600 dark:text-primary-400 bg-primary-50 dark:bg-primary-950 border-primary-100 dark:border-primary-800 hover:bg-primary-100 dark:hover:bg-primary-900"
                      onClick={prefillStandard}
                      size="sm"
                      type="button"
                      variant="outline"
                    >
                      {t("patterns.form.prefill_standard").toUpperCase()}
                    </Button>
                  )}
                    <Button
                      className="text-[9px] text-rose-600 dark:text-rose-400 bg-rose-50 dark:bg-rose-950/20 border-rose-100 dark:border-rose-950 hover:bg-rose-100 dark:hover:bg-rose-900/35"
                      onClick={onClear}
                    size="sm"
                    type="button"
                    variant="outline"
                  >
                    <Trash2 className="mr-1 inline-block" size={10} />
                    {t("patterns.form.clear_all").toUpperCase()}
                  </Button>
                </div>
              )}
            </div>
          </div>
  );
}

function getGridTitle(activeViewMode: ReturnType<typeof useCalendarPreview>["activeViewMode"], patternType: ReturnType<typeof useWorkingPatternForm>["patternType"], t: ReturnType<typeof useTranslation>["t"]) {
  if (activeViewMode === "preview") return t("patterns.form.view_mode_preview");
  if (patternType === "weekly") return t("patterns.form.weekly_grid_title");
  return t("patterns.form.cycle_grid_title") || "Cycle Schedule Grid";
}
