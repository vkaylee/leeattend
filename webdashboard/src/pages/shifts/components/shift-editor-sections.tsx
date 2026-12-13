import { ArrowLeft, History, Save } from "lucide-react";
import React from "react";
import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { Typography } from "@/components/ui/typography";
import { fetchLocations, fetchEmployers } from "@/lib/api";

import { useShiftEditor } from "../hooks/use-shift-editor";

interface ShiftEditorHeaderProps {
  isEditMode: boolean;
  isSaveDisabled: boolean;
  navBack: () => void;
  onOpenHistory: () => void;
  shiftId: string | undefined;
}

export function ShiftEditorHeader({ isEditMode, isSaveDisabled, navBack, onOpenHistory, shiftId }: ShiftEditorHeaderProps) {
  const { t } = useTranslation();

  return (
    <div className="flex flex-col md:flex-row md:items-center justify-between gap-6">
      <div className="flex items-center gap-4">
        <Button
          className="p-3 bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 hover:bg-slate-50 dark:hover:bg-slate-850 rounded-2xl shadow-sm text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200 active:scale-95 transition-all"
          onClick={navBack}
          type="button"
          variant="ghost"
        >
          <ArrowLeft size={18} />
        </Button>
        <div>
          <Typography
            className="text-3xl font-extrabold text-slate-700 dark:text-slate-250 tracking-tight uppercase"
            variant="h1"
          >
            {isEditMode
              ? t("shifts.modal.edit_subtitle", "Chỉnh sửa ca làm việc")
              : t("shifts.modal.setup_title", "Cài đặt ca làm việc")}
          </Typography>
          <Typography
            className="text-slate-450 dark:text-slate-500 text-xs font-bold uppercase tracking-wider mt-1"
            variant="p"
          >
            {isEditMode
              ? t("shifts.modal.edit_description", "Cập nhật các thông số của ca")
              : t("shifts.modal.setup_subtitle", "Thiết lập các thông số cơ bản cho ca làm việc mới")}
          </Typography>
        </div>
      </div>
      <div className="flex items-center gap-4">
        {isEditMode && shiftId ? (
          <Button
            data-testid="shift-history-btn"
            onClick={onOpenHistory}
            size="lg"
            type="button"
            variant="outline"
          >
            <History size={16} />
            {t("shifts.revisions.title", "Version History")}
          </Button>
        ) : null}
        <Button
          data-testid="shift-cancel-btn"
          onClick={navBack}
          size="lg"
          type="button"
          variant="outline"
        >
          {t("common.cancel").toUpperCase()}
        </Button>
        <Button
          className="flex items-center gap-2.5 shadow-md shadow-primary-500/10"
          data-testid="shift-save-btn"
          disabled={isSaveDisabled}
          size="lg"
          type="submit"
          variant="primary"
        >
          <Save size={16} />
          {(isEditMode
            ? t("shifts.modal.update_config_btn", "Cập nhật")
            : t("shifts.modal.save_shift_btn", "Lưu ca")
          ).toUpperCase()}
        </Button>
      </div>
    </div>
  );
}

type ShiftIdentityCardProps = Pick<ReturnType<typeof useShiftEditor>,
  | "employerId" | "locationId" | "setEmployerId" | "setLocationId"
  | "setShiftName" | "setShiftSymbol" | "shiftName" | "shiftSymbol"
> & {
  employers: Awaited<ReturnType<typeof fetchEmployers>> | undefined;
  locations: Awaited<ReturnType<typeof fetchLocations>> | undefined;
  locationsUnavailable: boolean;
};

export function ShiftIdentityCard({
  employerId, employers, locationId, locations, locationsUnavailable,
  setEmployerId, setLocationId, setShiftName, setShiftSymbol, shiftName, shiftSymbol,
}: ShiftIdentityCardProps) {
  const { t } = useTranslation();

  return (
    <div className="bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 rounded-2xl sm:rounded-[2.5rem] p-6 sm:p-10 shadow-sm space-y-6">
      <Typography
        className="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-[0.2em] border-b border-slate-50 dark:border-slate-800/80 pb-4"
        variant="h3"
      >
        {t("shifts.modal.basic_info", "Thông tin cơ bản").toUpperCase()}
      </Typography>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="space-y-2">
          <label
            className="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest"
            htmlFor="shift_name_input"
          >
            {t("shifts.table.shift_name")} <span className="text-red-500">*</span>
          </label>
          <input
            className="w-full bg-slate-50 dark:bg-slate-800 border-none rounded-2xl px-5 py-3.5 font-bold text-slate-700 dark:text-slate-200 focus:ring-2 focus:ring-primary-500 transition-all outline-none"
            id="shift_name_input"
            onChange={(e) => { setShiftName(e.target.value); }}
            placeholder={t("shifts.modal.name_placeholder")}
            required
            type="text"
            value={shiftName}
          />
        </div>

        <div className="space-y-2">
          <label
            className="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest"
            htmlFor="shift_symbol_input"
          >
            {t("shifts.modal.report_symbol", "Ký hiệu báo cáo")}
            <span className="ml-1 normal-case font-normal text-slate-400">
              (tối đa 10 ký tự)
            </span>
          </label>
          <input
            className="w-full bg-slate-50 dark:bg-slate-800 border-none rounded-2xl px-5 py-3.5 font-bold text-slate-700 dark:text-slate-200 focus:ring-2 focus:ring-primary-500 transition-all outline-none"
            id="shift_symbol_input"
            maxLength={10}
            onChange={(e) => { setShiftSymbol(e.target.value.slice(0, 10)); }}
            placeholder={t("shifts.modal.report_symbol_placeholder", "VD: S8, T8, FX...")}
            type="text"
            value={shiftSymbol}
          />
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 pt-2">
        <div aria-labelledby="shift_location_label" className="space-y-2" role="group">
          <span className="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest" id="shift_location_label">
            {t("shifts.modal.location", "Chi nhánh / Địa điểm Scope")}
          </span>
          {locationsUnavailable ? (
            <Typography className="text-sm text-slate-500 dark:text-slate-400" role="status" variant="p">
              {t("settings.locations.unavailable", "Work locations are unavailable for your account.")}
            </Typography>
          ) : (
            <Combobox
              clearOnEscape
              id="shift_location_input"
              onChange={setLocationId}
              options={[
                { value: "", label: t("shifts.modal.global_scope", "Toàn cục / Dùng chung") },
                ...(locations ?? []).map((loc) => ({
                  value: loc.id,
                  label: loc.name,
                  description: loc.timezone,
                })),
              ]}
              placeholder={t("shifts.modal.select_location", "Chọn địa điểm làm việc")}
              value={locationId ?? ""}
            />
          )}
        </div>

        <div className="space-y-2">
          <label
            className="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest"
            htmlFor="shift_employer_input"
          >
            {t("shifts.modal.employer", "Pháp nhân / Công ty Scope")}
          </label>
          <Combobox
            clearOnEscape
            id="shift_employer_input"
            onChange={setEmployerId}
            options={[
              { value: "", label: t("shifts.modal.global_scope", "Toàn cục / Dùng chung") },
              ...(employers ?? []).map((emp) => ({
                value: emp.id,
                label: emp.name,
                description: emp.tax_code ? `MST: ${emp.tax_code}` : undefined,
              })),
            ]}
            placeholder={t("shifts.modal.select_employer", "Chọn pháp nhân trực thuộc")}
            value={employerId ?? ""}
          />
        </div>
      </div>
    </div>
  );
}
