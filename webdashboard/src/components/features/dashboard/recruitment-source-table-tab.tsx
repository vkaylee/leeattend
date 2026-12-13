import type { TranslateFn } from "@/components/features/dashboard/dashboard-hr-utils";
import type { RecruitmentEffectivenessAnalytics } from "@/hooks/use-dashboard";

import { ChartTableTwin, type ChartTableColumn } from "@/components/features/dashboard/chart-table-twin";
import { Typography } from "@/components/ui/typography";

export function RecruitmentTableTab({ data, t }: { data: RecruitmentEffectivenessAnalytics; t: TranslateFn }) {
    const rows = data.by_source;

    if (rows.length === 0) {
        return (
            <div className="flex items-center justify-center h-48 text-slate-400">
                {t("common.no_data")}
            </div>
        );
    }

    const columns: ChartTableColumn<(typeof rows)[number]>[] = [
        { header: t("dashboard.hr.effective_source"), key: "source_name" },
        { header: t("dashboard.hr.effective_source_type"), key: "source_type" },
        { header: t("dashboard.hr.effective_hires"), key: "hires", numeric: true },
        {
            header: t("dashboard.hr.effective_hires_ratio"),
            key: "hires_ratio",
            numeric: true,
            render: (r) => (r.hires_ratio != null ? `${r.hires_ratio}%` : t("dashboard.hr.rate_no_value")),
        },
        { header: t("dashboard.hr.effective_retained_90d"), key: "retained_90d", numeric: true },
        {
            header: t("dashboard.hr.effective_retention_90d"),
            key: "retention_90d",
            numeric: true,
            render: (r) => (r.retention_90d != null ? `${r.retention_90d}%` : t("dashboard.hr.rate_no_value")),
        },
        {
            header: t("dashboard.hr.effective_cost_per_hire"),
            key: "cost_per_hire",
            numeric: true,
            render: (r) => (r.cost_per_hire_available && r.cost_per_hire != null ? r.cost_per_hire : t("dashboard.hr.rate_no_value")),
        },
        { header: t("dashboard.hr.effective_turnover"), key: "turnover_in_range", numeric: true },
    ];

    return (
        <div>
            <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                {t("dashboard.hr.effective_source_table")}
            </Typography>
            <ChartTableTwin
                caption={t("dashboard.hr.effective_source_table")}
                columns={columns}
                rows={rows}
                searchableKeys={["source_name", "source_type"]}
            />
        </div>
    );
}
