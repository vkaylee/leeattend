import { useQueries } from "@tanstack/react-query";
import { useNavigate, useParams } from "@tanstack/react-router";
import React, { useState } from "react";
import { useTranslation } from "react-i18next";

import { ShiftRevisionHistoryDialog } from "@/components/shifts/shift-revision-history-dialog";
import { ShiftTimelinePreview } from "@/components/shifts/shift-timeline-preview";
import ConfirmDialog from "@/components/ui/confirm-dialog";
import { fetchLocations, fetchEmployers } from "@/lib/api";

import { CorrectionConfigCard } from "./components/correction-config-card";
import { IntervalEditorCard } from "./components/interval-editor-card";
import { ShiftEditorHeader, ShiftIdentityCard } from "./components/shift-editor-sections";
import { useShiftEditor } from "./hooks/use-shift-editor";

export default function ShiftEditorPage() {
  const { t } = useTranslation();
  const { shiftId } = useParams({ strict: false });
  const navigate = useNavigate();

  const {
    isEditMode,
    isLoadingShifts,
    shiftName,
    setShiftName,
    shiftSymbol,
    setShiftSymbol,
    locationId,
    setLocationId,
    employerId,
    setEmployerId,
    handleSubmit,
    isSaveDisabled,
    blocker,
    intervalDrafts,
    addInterval,
    removeInterval,
    updateIntervalDraft,
    isCorrection,
    setIsCorrection,
    correctionEffectiveDate,
    setCorrectionEffectiveDate,
    changeReason,
    setChangeReason,
  } = useShiftEditor(shiftId);

  // Parallel fetch — locations and employers are independent
  const [{ data: locations, isError: locationsUnavailable }, { data: employers }] = useQueries({
    queries: [
      {
        queryKey: ["locations"],
        queryFn: fetchLocations,
        retry: false,
        meta: { suppressErrorToast: [403] },
      },
      {
        queryKey: ["employers"],
        queryFn: () => fetchEmployers(),
      },
    ],
  });

  const [historyOpen, setHistoryOpen] = useState(false);

  if (isEditMode && isLoadingShifts) {
    return (
      <div className="p-12 space-y-8 animate-pulse max-w-7xl mx-auto">
        <div className="h-10 w-64 bg-slate-200 dark:bg-slate-800 rounded-full" />
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-10">
          <div className="lg:col-span-2 h-[30rem] bg-slate-200 dark:bg-slate-800 rounded-2xl sm:rounded-[2.5rem]" />
          <div className="h-96 bg-slate-200 dark:bg-slate-800 rounded-2xl sm:rounded-[2.5rem]" />
        </div>
      </div>
    );
  }

  const navBack = () => {
    void navigate({ to: "/shifts", search: { tab: "directory", view: "week" } });
  };

  return (
    <form
      className="max-w-7xl mx-auto space-y-10 pb-20 animate-in fade-in duration-500"
      onSubmit={handleSubmit}
    >
      {/* Page Header */}
      <ShiftEditorHeader
        isEditMode={isEditMode}
        isSaveDisabled={isSaveDisabled}
        navBack={navBack}
        onOpenHistory={() => { setHistoryOpen(true); }}
        shiftId={shiftId}
      />

      {/* Two-Column Form Layout */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-10">
        {/* Left Column */}
        <div className="lg:col-span-2 space-y-8">
          {/* Card 1: Shift Identity */}
          <ShiftIdentityCard
            employerId={employerId}
            employers={employers}
            locationId={locationId}
            locations={locations}
            locationsUnavailable={locationsUnavailable}
            setEmployerId={setEmployerId}
            setLocationId={setLocationId}
            setShiftName={setShiftName}
            setShiftSymbol={setShiftSymbol}
            shiftName={shiftName}
            shiftSymbol={shiftSymbol}
          />

          {/* Card 2: Intervals */}
          <IntervalEditorCard
            intervalDrafts={intervalDrafts}
            onAddInterval={addInterval}
            onRemoveInterval={removeInterval}
            onUpdateInterval={updateIntervalDraft}
          />

          {/* Card 3: Correction Config (Only in Edit Mode) */}
          {isEditMode ? (
            <CorrectionConfigCard
              changeReason={changeReason}
              correctionEffectiveDate={correctionEffectiveDate}
              isCorrection={isCorrection}
              onChangeReasonChange={setChangeReason}
              onCorrectionChange={setIsCorrection}
              onEffectiveDateChange={setCorrectionEffectiveDate}
            />
          ) : null}
        </div>

        {/* Right Column: Visual Timeline Preview */}
        <div className="space-y-8">
          <ShiftTimelinePreview intervals={intervalDrafts} />
        </div>
      </div>

      {/* Confirm Navigation Dialog */}
      <ConfirmDialog
        cancelLabel={t("patterns.form.unsaved_changes_cancel", "Hủy bỏ")}
        confirmLabel={t("patterns.form.unsaved_changes_confirm", "Rời đi")}
        isOpen={blocker.status === "blocked"}
        message={t(
          "patterns.form.unsaved_changes",
          "Bạn có thay đổi chưa lưu. Bạn có chắc chắn muốn rời khỏi trang này không?",
        )}
        onClose={() => blocker.reset?.()}
        onConfirm={() => blocker.proceed?.()}
        title={t("common.warning", "Cảnh báo")}
        variant="warning"
      />

      {/* Version History Dialog */}
      {shiftId ? (
        <ShiftRevisionHistoryDialog isOpen={historyOpen}
        onClose={() => { setHistoryOpen(false); }}
        shiftId={shiftId}
        shiftName={shiftName}  />
      ) : null}
    </form>
  );
}
