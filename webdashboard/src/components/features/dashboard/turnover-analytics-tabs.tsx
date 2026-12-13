import { useMemo } from "react";

import {
    Bar,
    BarChart,
    CartesianGrid,
    ResponsiveContainer,
    Tooltip,
    XAxis,
    YAxis,
} from "recharts";

import type { TurnoverAnalytics } from "@/hooks/use-dashboard";

import { ChartTableTwin, type ChartTableColumn } from "@/components/features/dashboard/chart-table-twin";
import {
    HR_CHART_TOOLTIP_STYLE as TOOLTIP_STYLE,
    type TranslateFn,
} from "@/components/features/dashboard/dashboard-hr-utils";
import { OverviewTab } from "@/components/features/dashboard/turnover-analytics-overview";
import { Typography } from "@/components/ui/typography";
import { colorByEntity } from "@/lib/stable-colors";

export type TurnoverTabKey = "overview" | "tenure" | "source" | "department" | "reasons" | "breakdown";

const CLASSIFICATION_COLORS: Record<string, string> = {
    voluntary: "#22c55e",
    involuntary: "#ef4444",
    unknown: "#94a3b8",
};

export function ActiveTurnoverTab({
    activeTab,
    data,
    formatDate,
    t,
}: {
    activeTab: TurnoverTabKey;
    data: TurnoverAnalytics;
    formatDate: (d: string | Date | null | undefined) => string;
    t: TranslateFn;
}) {
    switch (activeTab) {
        case "overview":
            return <OverviewTab data={data} formatDate={formatDate} t={t} />;
        case "tenure":
            return <TenureTab data={data} t={t} />;
        case "source":
            return <SourceTab data={data} t={t} />;
        case "department":
            return <DepartmentTab data={data} t={t} />;
        case "reasons":
            return <ReasonsTab data={data} t={t} />;
        case "breakdown":
            return <BreakdownTab data={data} t={t} />;
    }
}

function HorizontalBarChart<T extends { count: number }>({
    rows,
    nameKey,
    colorKey,
    chartKey,
    emptyMessage,
    t: _t,
}: {
    rows: T[];
    nameKey: (row: T) => string;
    colorKey: (row: T) => string;
    chartKey: string;
    emptyMessage: string;
    t: TranslateFn;
}) {
    const chartData = useMemo(
        () => rows.filter((r) => r.count > 0).map((r) => ({
            name: nameKey(r),
            value: r.count,
            fill: colorByEntity(colorKey(r)),
        })),
        [rows, nameKey, colorKey],
    );

    if (chartData.length === 0) {
        return (
            <div className="flex items-center justify-center h-48 text-slate-400">
                {emptyMessage}
            </div>
        );
    }

    const columns: ChartTableColumn<(typeof chartData)[number]>[] = [
        { header: "common.name", key: "name" },
        { header: "dashboard.hr.people", key: "value", numeric: true },
    ];

    return (
        <div>
            <div aria-label={chartKey} role="img">
                <ResponsiveContainer height={Math.max(200, chartData.length * 44)} width="100%">
                    <BarChart data={chartData} layout="vertical" margin={{ top: 10, right: 20, left: 10, bottom: 10 }}>
                        <CartesianGrid horizontal={false} stroke="#e2e8f0" strokeDasharray="3 3" />
                        <XAxis
                            allowDecimals={false}
                            axisLine={false}
                            tick={{ fontSize: 11, fill: "#94a3b8" }}
                            tickLine={false}
                            type="number"
                        />
                        <YAxis
                            axisLine={false}
                            dataKey="name"
                            tick={{ fontSize: 11, fill: "#94a3b8" }}
                            tickLine={false}
                            type="category"
                            width={120}
                        />
                        <Tooltip contentStyle={TOOLTIP_STYLE} />
                        <Bar dataKey="value" radius={[0, 8, 8, 0]} />
                    </BarChart>
                </ResponsiveContainer>
            </div>
            <ChartTableTwin
                caption={chartKey}
                columns={columns}
                rows={chartData}
                searchableKeys={["name"]}
            />
        </div>
    );
}

function TenureTab({ data, t }: { data: TurnoverAnalytics; t: TranslateFn }) {
    return (
        <HorizontalBarChart
            chartKey={t("dashboard.hr.turnover_tenure")}
            colorKey={(r) => r.bucket}
            emptyMessage={t("common.no_data")}
            nameKey={(r) => r.bucket}
            rows={data.tenure_distribution}
            t={t}
        />
    );
}

function SourceTab({ data, t }: { data: TurnoverAnalytics; t: TranslateFn }) {
    const known: Record<string, string> = {
        direct: "#22c55e",
        referral: "#3b82f6",
        agency: "#f59e0b",
    };
    return (
        <HorizontalBarChart
            chartKey={t("dashboard.hr.turnover_by_source")}
            colorKey={(r) => known[r.source_type] ?? r.source_type}
            emptyMessage={t("common.no_data")}
            nameKey={(r) => r.source_name}
            rows={data.by_source}
            t={t}
        />
    );
}

function DepartmentTab({ data, t }: { data: TurnoverAnalytics; t: TranslateFn }) {
    return (
        <HorizontalBarChart
            chartKey={t("dashboard.hr.turnover_by_dept")}
            colorKey={(r) => r.department_name}
            emptyMessage={t("common.no_data")}
            nameKey={(r) => r.department_name}
            rows={data.by_department}
            t={t}
        />
    );
}

function ReasonsTab({ data, t }: { data: TurnoverAnalytics; t: TranslateFn }) {
    const classificationRows = data.classification.length > 0
        ? data.classification.map((c) => ({
            name: t(`dashboard.hr.${c.classification}`),
            value: c.count,
            fill: CLASSIFICATION_COLORS[c.classification] ?? "#94a3b8",
        }))
        : [];

    const columns: ChartTableColumn<(typeof classificationRows)[number]>[] = [
        { header: t("dashboard.hr.classification"), key: "name" },
        { header: t("dashboard.hr.people"), key: "value", numeric: true },
    ];

    return (
        <div className="space-y-8">
            <div>
                <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                    {t("dashboard.hr.termination_reasons")}
                </Typography>
                <HorizontalBarChart
                    chartKey={t("dashboard.hr.termination_reasons")}
                    colorKey={(r) => r.reason}
                    emptyMessage={t("common.no_data")}
                    nameKey={(r) => r.reason}
                    rows={data.termination_reasons}
                    t={t}
                />
            </div>

            {classificationRows.length > 0 ? (
                <div>
                    <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                        {t("dashboard.hr.classification")}
                    </Typography>
                    <div aria-label={t("dashboard.hr.classification")} role="img">
                        <ResponsiveContainer height={160} width="100%">
                            <BarChart data={classificationRows} layout="vertical" margin={{ top: 10, right: 20, left: 10, bottom: 10 }}>
                                <CartesianGrid horizontal={false} stroke="#e2e8f0" strokeDasharray="3 3" />
                                <XAxis allowDecimals={false} axisLine={false} tick={{ fontSize: 11, fill: "#94a3b8" }} tickLine={false} type="number" />
                                <YAxis axisLine={false} dataKey="name" tick={{ fontSize: 11, fill: "#94a3b8" }} tickLine={false} type="category" width={110} />
                                <Tooltip contentStyle={TOOLTIP_STYLE} />
                                <Bar dataKey="value" radius={[0, 8, 8, 0]} />
                            </BarChart>
                        </ResponsiveContainer>
                    </div>
                    <ChartTableTwin
                        caption={t("dashboard.hr.classification")}
                        columns={columns}
                        rows={classificationRows}
                        searchableKeys={["name"]}
                    />
                </div>
            ) : null}
        </div>
    );
}

function BreakdownTab({ data, t }: { data: TurnoverAnalytics; t: TranslateFn }) {
    return (
        <div className="grid gap-8 xl:grid-cols-2">
            <div>
                <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                    {t("dashboard.hr.by_employment_type")}
                </Typography>
                <HorizontalBarChart
                    chartKey={t("dashboard.hr.by_employment_type")}
                    colorKey={(r) => r.employment_type}
                    emptyMessage={t("common.no_data")}
                    nameKey={(r) => r.employment_type}
                    rows={data.by_employment_type}
                    t={t}
                />
            </div>
            <div>
                <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                    {t("dashboard.hr.by_location")}
                </Typography>
                <HorizontalBarChart
                    chartKey={t("dashboard.hr.by_location")}
                    colorKey={(r) => r.location_name}
                    emptyMessage={t("common.no_data")}
                    nameKey={(r) => r.location_name}
                    rows={data.by_location}
                    t={t}
                />
            </div>
            <div className="xl:col-span-2">
                <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                    {t("dashboard.hr.by_manager")}
                </Typography>
                <HorizontalBarChart
                    chartKey={t("dashboard.hr.by_manager")}
                    colorKey={(r) => r.manager_name}
                    emptyMessage={t("common.no_data")}
                    nameKey={(r) => r.manager_name}
                    rows={data.by_manager}
                    t={t}
                />
            </div>
        </div>
    );
}
