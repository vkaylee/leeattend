import type { PeriodOption, TranslateFn } from "@/components/features/dashboard/dashboard-hr-utils";

import { DashboardDateRange } from "@/components/features/dashboard/dashboard-date-range";
import { Typography } from "@/components/ui/typography";

type ComparisonKey = "none" | "previous_period" | "same_period_last_year";

export function ChartHeader({
    t,
    periods,
    selectedPeriod,
    setSelectedPeriod,
    customRange,
    setCustomRange,
    comparison,
    setComparison,
    departmentIds,
    setDepartmentIds,
    sourceTypes,
    setSourceTypes,
    sourceNameFilter,
    setSourceNameFilter,
    departments,
}: {
    t: TranslateFn;
    periods: PeriodOption[];
    selectedPeriod: string;
    setSelectedPeriod: (v: string) => void;
    customRange: { startDate: string; endDate: string };
    setCustomRange: (r: { startDate: string; endDate: string }) => void;
    comparison: ComparisonKey;
    setComparison: (c: ComparisonKey) => void;
    departmentIds: string[];
    setDepartmentIds: (v: string[]) => void;
    sourceTypes: string[];
    setSourceTypes: (v: string[]) => void;
    sourceNameFilter: string;
    setSourceNameFilter: (v: string) => void;
    departments: { id: string; name: string }[];
}) {
    const comparisonOptions: { label: string; value: ComparisonKey }[] = [
        { label: t("dashboard.hr.previous_period"), value: "previous_period" },
        { label: t("dashboard.hr.same_period_last_year"), value: "same_period_last_year" },
        { label: t("dashboard.hr.no_comparison"), value: "none" },
    ];

    const sourceTypeOptions = [
        { label: t("dashboard.hr.effective_source_direct"), value: "direct" },
        { label: t("dashboard.hr.effective_source_referral"), value: "referral" },
        { label: t("dashboard.hr.effective_source_agency"), value: "agency" },
    ];

    return (
        <div className="flex flex-col gap-4 mb-6">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
                <div>
                    <Typography className="text-lg font-semibold text-slate-800 dark:text-slate-200" variant="h3">
                        {t("dashboard.hr.effective_title")}
                    </Typography>
                    <Typography className="text-sm text-slate-500 dark:text-slate-400 mt-1" variant="p">
                        {t("dashboard.hr.effective_subtitle")}
                    </Typography>
                </div>

                <div className="flex min-w-0 max-w-full flex-wrap items-center gap-3 sm:justify-end">
                    <select
                        aria-label={t("dashboard.hr.comparison")}
                        className="min-w-0 max-w-full text-xs font-bold text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-800 px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-primary-500 uppercase tracking-widest cursor-pointer"
                        onChange={(e) => { setComparison(e.target.value as ComparisonKey); }}
                        value={comparison}
                    >
                        {comparisonOptions.map((o) => (
                            <option key={o.value} value={o.value}>{o.label}</option>
                        ))}
                    </select>

                    <select
                        aria-label={t("dashboard.hr.turnover_period")}
                        className="min-w-0 max-w-full text-xs font-bold text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-800 px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-primary-500 uppercase tracking-widest cursor-pointer"
                        onChange={(e) => { setSelectedPeriod(e.target.value); }}
                        value={selectedPeriod}
                    >
                        {periods.map((p) => (
                            <option key={p.value} value={p.value}>
                                {p.label}
                            </option>
                        ))}
                    </select>
                </div>
            </div>

            {selectedPeriod === "custom" ? (
                <DashboardDateRange
                    endDate={customRange.endDate}
                    onChange={setCustomRange}
                    startDate={customRange.startDate}
                />
            ) : null}

            {/* Self-contained filter row — matches the turnover widget's decision to keep
                the executive global filter bar separate. */}
            <div className="flex flex-wrap items-center gap-3">
                <select
                    aria-label={t("dashboard.hr.effective_department_filter")}
                    className="min-w-[140px] max-w-full text-xs font-bold text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-800 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-primary-500 uppercase tracking-widest cursor-pointer"
                    onChange={(e) => {
                        const value = e.target.value;
                        if (value === "") {
                            setDepartmentIds([]);
                        } else {
                            setDepartmentIds([value]);
                        }
                    }}
                    value={departmentIds.length === 1 ? departmentIds[0] : ""}
                >
                    <option value="">{t("dashboard.hr.effective_all_departments")}</option>
                    {departments.map((d) => (
                        <option key={d.id} value={d.id}>{d.name}</option>
                    ))}
                </select>

                <select
                    aria-label={t("dashboard.hr.effective_source_type_filter")}
                    className="min-w-[140px] max-w-full text-xs font-bold text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-800 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-primary-500 uppercase tracking-widest cursor-pointer"
                    onChange={(e) => {
                        const value = e.target.value;
                        if (value === "") {
                            setSourceTypes([]);
                        } else {
                            setSourceTypes([value]);
                        }
                    }}
                    value={sourceTypes.length === 1 ? sourceTypes[0] : ""}
                >
                    <option value="">{t("dashboard.hr.effective_all_source_types")}</option>
                    {sourceTypeOptions.map((o) => (
                        <option key={o.value} value={o.value}>{o.label}</option>
                    ))}
                </select>

                <input
                    aria-label={t("dashboard.hr.effective_source_name_filter")}
                    className="min-w-[160px] max-w-full text-xs font-bold text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-800 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-primary-500 placeholder:text-slate-400"
                    onChange={(e) => { setSourceNameFilter(e.target.value); }}
                    placeholder={t("dashboard.hr.effective_source_name_placeholder")}
                    value={sourceNameFilter}
                />
            </div>
        </div>
    );
}
