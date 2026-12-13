/** Translation function accepting optional i18next interpolation options. */
export type TranslateFn = (key: string, options?: Record<string, string | number>) => string;

export interface PeriodOption {
  endDate: string;
  label: string;
  startDate: string;
  value: string;
}

export interface AnalyticsWarning {
  code: string;
  message: string;
}

export const HR_CHART_TOOLTIP_STYLE = {
  borderRadius: "12px",
  border: "none",
  boxShadow: "0 4px 20px rgba(0,0,0,0.1)",
  fontSize: 12,
};

export function toISODate(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

export function getDefaultDateRange(days = 30): { startDate: string; endDate: string } {
  const now = new Date();
  const start = new Date(now);
  start.setDate(start.getDate() - (days - 1));
  return { startDate: toISODate(start), endDate: toISODate(now) };
}

export function getHrPeriodOptions(t: TranslateFn): PeriodOption[] {
  const today = new Date();
  const endDate = toISODate(today);

  const months3 = new Date(today.getFullYear(), today.getMonth() - 3, 1);
  const months6 = new Date(today.getFullYear(), today.getMonth() - 6, 1);

  const year1 = new Date(today);
  year1.setFullYear(year1.getFullYear() - 1);

  const year2 = new Date(today);
  year2.setFullYear(year2.getFullYear() - 2);

  return [
    { label: t("dashboard.hr.turnover_period_3m"), value: "3m", startDate: toISODate(months3), endDate },
    { label: t("dashboard.hr.turnover_period_6m"), value: "6m", startDate: toISODate(months6), endDate },
    { label: t("dashboard.hr.turnover_period_1y"), value: "1y", startDate: toISODate(year1), endDate },
    { label: t("dashboard.hr.turnover_period_2y"), value: "2y", startDate: toISODate(year2), endDate },
    { label: t("dashboard.hr.custom_range"), value: "custom", startDate: "", endDate: "" },
  ];
}
