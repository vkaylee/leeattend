import { useBlocker, useNavigate, useParams } from "@tanstack/react-router";
import {
  ArrowLeft,
  Save,
} from "lucide-react";
import React, { useState } from "react";
import { useTranslation } from "react-i18next";

import type { UpdateWorkingPatternRequest } from "@/lib/api/types";

import Button from "@/components/ui/button";
import ConfirmDialog from "@/components/ui/confirm-dialog";
import { useToast } from "@/components/ui/toast";
import { Typography } from "@/components/ui/typography";
import { useCalendarPreview } from "@/hooks/use-calendar-preview";
import { useWorkingPatternForm, isCycleLengthInvalid, convertGridToDetails } from "@/hooks/use-working-pattern-form";
import { WorkingPatternCalendarPreview } from "@/pages/attendance/components/working-pattern-calendar-preview";
import { WorkingPatternDesignEditor } from "@/pages/attendance/components/working-pattern-design-editor";
import { PatternGridToolbar } from "@/pages/attendance/components/working-pattern-grid-toolbar";
import { WorkingPatternSettingsSidebar } from "@/pages/attendance/components/working-pattern-settings-sidebar";

export default function WorkingPatternsEditorPage() {
  const { t } = useTranslation();
  const { patternId } = useParams({ strict: false });
  const navigate = useNavigate();
  const toast = useToast();
  const [isClearConfirmOpen, setIsClearConfirmOpen] = useState(false);

  const {
    isEditMode,
    isLoadingPatterns,
    shifts,
    name,
    setName,
    description,
    setDescription,
    patternType,
    handlePatternTypeChange,
    cycleLengthDays,
    handleCycleLengthChange,
    grid,
    addShiftToDay,
    removeShiftFromDay,
    clearAllDays,
    prefillStandard,
    createPattern,
    updatePattern,
    isDirty,
    setIsDirty,
    isSaving,
  } = useWorkingPatternForm(patternId);

  const handleSubmit = (e: React.SyntheticEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      toast.error(t("patterns.validation_name_required"));
      return;
    }
    if (isCycleLengthInvalid(patternType, cycleLengthDays)) {
      toast.error(t("patterns.validation_cycle_length_invalid"));
      return;
    }

    const details = convertGridToDetails(grid);

    const payload = {
      name: name.trim(),
      description: description.trim() || undefined,
      pattern_type: patternType,
      cycle_length_days: patternType === "rotation" ? cycleLengthDays : undefined,
      details,
    };

    if (isEditMode) {
      updatePattern(payload as UpdateWorkingPatternRequest);
    } else {
      createPattern(payload);
    }
  };

  const {
    activeViewMode,
    setActiveViewMode,
    previewAnchorDate,
    setPreviewAnchorDate,
    previewYear,
    previewMonth,
    handlePreviousMonth,
    handleNextMonth,
    generateCalendarCells,
  } = useCalendarPreview();

  const blocker = useBlocker({
    shouldBlockFn: () => isDirty,
    withResolver: true,
  });

  const handleConfirmClear = () => {
    clearAllDays();
    setIsClearConfirmOpen(false);
  };


  if (isEditMode && isLoadingPatterns) return <PatternEditorSkeleton />;

  const gridRows = getGridRows(patternType, cycleLengthDays, t);

  return (
    <form className="max-w-7xl mx-auto space-y-6 pb-20 animate-in fade-in duration-500" onSubmit={handleSubmit}>
      <PatternEditorHeader isEditMode={isEditMode} isSaving={isSaving} onCancel={() => { void navigate({ to: "/shifts/rules", search: { tab: "patterns" } }); }} t={t} />

      {/* Main Two-Column Content */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-10">
        <WorkingPatternSettingsSidebar
          cycleLengthDays={cycleLengthDays}
          description={description}
          handleCycleLengthChange={handleCycleLengthChange}
          handlePatternTypeChange={handlePatternTypeChange}
          name={name}
          patternType={patternType}
          setDescription={setDescription}
          setIsDirty={setIsDirty}
          setName={setName}
        />

        {/* Right Column: Interactive Schedule Grid */}
        <div className="lg:col-span-2 bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 rounded-2xl sm:rounded-[2.5rem] p-6 sm:p-10 shadow-sm flex flex-col">
          <PatternGridToolbar activeViewMode={activeViewMode} onClear={() => { setIsClearConfirmOpen(true); }} patternType={patternType} prefillStandard={prefillStandard} setActiveViewMode={setActiveViewMode} t={t} />

          {activeViewMode === "preview" ? (
            <WorkingPatternCalendarPreview
              cycleLengthDays={cycleLengthDays}
              generateCalendarCells={generateCalendarCells}
              grid={grid}
              handleNextMonth={handleNextMonth}
              handlePreviousMonth={handlePreviousMonth}
              previewAnchorDate={previewAnchorDate}
              previewMonth={previewMonth}
              previewYear={previewYear}
              setPreviewAnchorDate={setPreviewAnchorDate}
              shifts={shifts}
            />
          ) : (
            <WorkingPatternDesignEditor
              addShiftToDay={addShiftToDay}
              grid={grid}
              gridRows={gridRows}
              patternType={patternType}
              removeShiftFromDay={removeShiftFromDay}
              shifts={shifts}
            />
          )}
        </div>
      </div>

      {/* ConfirmDialogs */}
      <ConfirmDialog
        cancelLabel={t("patterns.form.unsaved_changes_cancel")}
        confirmLabel={t("patterns.form.unsaved_changes_confirm")}
        isOpen={blocker.status === "blocked"}
        message={t("patterns.form.unsaved_changes")}
        onClose={() => { blocker.reset?.(); }}
        onConfirm={() => { blocker.proceed?.(); }}
        title={t("common.warning")}
        variant="warning"
      />

      <ConfirmDialog
        cancelLabel={t("common.cancel")}
        confirmLabel={t("common.confirm")}
        isOpen={isClearConfirmOpen}
        message={t("patterns.form.clear_all_confirm")}
        onClose={() => { setIsClearConfirmOpen(false); }}
        onConfirm={handleConfirmClear}
        title={t("patterns.form.clear_all")}
        variant="danger"
      />
    </form>
  );
}


function PatternEditorHeader({ isEditMode, isSaving, onCancel, t }: { isEditMode: boolean; isSaving: boolean; onCancel: () => void; t: ReturnType<typeof useTranslation>["t"] }) {
  return (
    <>
      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-6">
        <div className="flex items-center gap-4">
          <Button className="p-3 bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-850 hover:bg-slate-50 dark:hover:bg-slate-800 rounded-2xl shadow-sm text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200 active:scale-95 transition-all"
            onClick={onCancel}
            type="button"
            variant="ghost"
          >
            <ArrowLeft size={18} />
          </Button>
          <div>
            <Typography className="text-2xl font-bold tracking-tight text-slate-850 dark:text-slate-100 normal-case mb-0.5" variant="h3">
              {isEditMode ? t("patterns.form.editor_title_edit") : t("patterns.form.editor_title_new")}
            </Typography>
            <Typography className="text-xs text-slate-500 dark:text-slate-400 font-medium normal-case tracking-normal" variant="small">
              {isEditMode ? t("patterns.view_details") : t("patterns.modal.subtitle")}
            </Typography>
          </div>
        </div>
        <div className="flex items-center gap-4">
          <Button
            onClick={onCancel}
            size="lg"
            variant="outline"
          >
            {t("common.cancel").toUpperCase()}
          </Button>
          <Button
            className="flex items-center gap-2.5 shadow-md shadow-primary-500/10"
            disabled={isSaving}
            size="lg"
            type="submit"
            variant="secondary"
          >
            <Save size={16} />
            {t("patterns.modal.submit_btn").toUpperCase()}
          </Button>
        </div>
      </div>
    </>
  );
}

function getGridRows(patternType: ReturnType<typeof useWorkingPatternForm>["patternType"], cycleLengthDays: number, t: ReturnType<typeof useTranslation>["t"]) {
  const daysOfWeekFull = [
    t("days.sunday"), t("days.monday"), t("days.tuesday"), t("days.wednesday"),
    t("days.thursday"), t("days.friday"), t("days.saturday"),
  ];
  return patternType === "weekly"
    ? daysOfWeekFull
    : Array.from({ length: cycleLengthDays }, (_, i) => t("patterns.form.day_index", { index: i + 1 }));
}

function PatternEditorSkeleton() {
  return (
    <div className="p-12 space-y-8 animate-pulse max-w-7xl mx-auto">
      <div className="h-10 w-64 bg-slate-200 dark:bg-slate-800 rounded-full" />
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-10">
        <div className="h-96 bg-slate-200 dark:bg-slate-800 rounded-2xl sm:rounded-[2.5rem]" />
        <div className="lg:col-span-2 h-[30rem] bg-slate-200 dark:bg-slate-800 rounded-2xl sm:rounded-[2.5rem]" />
      </div>
    </div>
  );
}
