import { useMemo } from "react";

import { CartesianGrid, Legend, Line, LineChart, ReferenceLine, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";

import type { TurnoverAnalytics } from "@/hooks/use-dashboard";

import { ChartTableTwin, type ChartTableColumn } from "@/components/features/dashboard/chart-table-twin";
import { HR_CHART_TOOLTIP_STYLE as TOOLTIP_STYLE, type TranslateFn } from "@/components/features/dashboard/dashboard-hr-utils";
import { Typography } from "@/components/ui/typography";

const TREND_RATE_COLOR = "#6366f1";
const TREND_LEAVERS_COLOR = "#ef4444";

export function OverviewTab({ data, t, formatDate }: { data: TurnoverAnalytics; t: TranslateFn; formatDate: (d: string | Date | null | undefined) => string }) {
    return (
        <>
            {data.monthly_trend.length > 0 ? <TrendChart data={data.monthly_trend} formatDate={formatDate} t={t} /> : null}
            {data.cohort_retention.length > 0 ? <CohortChart data={data.cohort_retention} t={t} /> : null}
        </>
    );
}

function TrendChart({ data, t, formatDate }: { data: TurnoverAnalytics["monthly_trend"]; t: TranslateFn; formatDate: (d: string | Date | null | undefined) => string }) {
    const chartData = useMemo(
        () => data.map((point) => ({
            ...point,
            label: formatDate(point.month),
            turnover_rate_value: point.turnover_rate.value != null ? parseFloat(point.turnover_rate.value) : null,
        })),
        [data, formatDate],
    );

    const columns: ChartTableColumn<(typeof chartData)[number]>[] = [
        { header: t("common.date"), key: "label" },
        { header: t("dashboard.hr.headcount"), key: "headcount", numeric: true },
        { header: t("dashboard.hr.leavers"), key: "leavers", numeric: true },
        {
            header: t("dashboard.hr.turnover_rate"),
            key: "turnover_rate",
            numeric: true,
            render: (r) => r.turnover_rate.value ?? t("dashboard.hr.rate_no_value"),
        },
    ];

    return (
        <div>
            <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                {t("dashboard.hr.monthly_trend")}
            </Typography>
            <div aria-label={t("dashboard.hr.monthly_trend")} role="img">
                <ResponsiveContainer height={260} width="100%">
                    <LineChart data={chartData} margin={{ top: 5, right: 10, left: -20, bottom: 5 }}>
                        <CartesianGrid className="text-slate-100 dark:text-slate-800" stroke="currentColor" strokeDasharray="3 3" />
                        <XAxis
                            axisLine={false}
                            className="text-slate-400 dark:text-slate-500"
                            dataKey="label"
                            interval="preserveStartEnd"
                            tick={{ fontSize: 9, fontWeight: 700, fill: "currentColor" }}
                            tickLine={false}
                        />
                        <YAxis
                            allowDecimals={false}
                            axisLine={false}
                            className="text-slate-400 dark:text-slate-500"
                            tick={{ fontSize: 9, fontWeight: 700, fill: "currentColor" }}
                            tickLine={false}
                            yAxisId="headcount"
                        />
                        <YAxis
                            allowDecimals
                            axisLine={false}
                            className="text-slate-400 dark:text-slate-500"
                            orientation="right"
                            tick={{ fontSize: 9, fontWeight: 700, fill: "currentColor" }}
                            tickLine={false}
                            width={40}
                            yAxisId="rate"
                        />
                        <Tooltip contentStyle={TOOLTIP_STYLE} />
                        <Legend
                            wrapperStyle={{ fontSize: "9px", fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.15em" }}
                        />
                        <Line
                            dataKey="headcount"
                            dot={{ r: 3 }}
                            name={t("dashboard.hr.headcount")}
                            stroke={TREND_RATE_COLOR}
                            strokeWidth={2.5}
                            type="monotone"
                            yAxisId="headcount"
                        />
                        <Line
                            dataKey="leavers"
                            dot={{ r: 3 }}
                            name={t("dashboard.hr.leavers")}
                            stroke={TREND_LEAVERS_COLOR}
                            strokeWidth={2.5}
                            type="monotone"
                            yAxisId="headcount"
                        />
                        <Line
                            dataKey="turnover_rate_value"
                            dot={false}
                            name={t("dashboard.hr.turnover_rate")}
                            stroke="#8b5cf6"
                            strokeDasharray="5 4"
                            strokeWidth={2}
                            type="monotone"
                            yAxisId="rate"
                        />
                        <ReferenceLine
                            stroke="#f59e0b"
                            strokeDasharray="4 4"
                            strokeWidth={1}
                            y={data[0]?.turnover_rate.value != null ? parseFloat(data[0].turnover_rate.value) : undefined}
                            yAxisId="rate"
                        />
                    </LineChart>
                </ResponsiveContainer>
            </div>
            <ChartTableTwin
                caption={t("dashboard.hr.monthly_trend")}
                columns={columns}
                rows={chartData}
                searchableKeys={["label"]}
            />
        </div>
    );
}

function CohortChart({ data, t }: { data: TurnoverAnalytics["cohort_retention"]; t: TranslateFn }) {
    const chartData = useMemo(
        () => data.map((row) => ({
            ...row,
            retention_value: row.retention_rate != null ? parseFloat(row.retention_rate) : null,
        })),
        [data],
    );

    const columns: ChartTableColumn<(typeof chartData)[number]>[] = [
        { header: t("dashboard.hr.cohort_month"), key: "cohort_month" },
        { header: t("dashboard.hr.months_since_hire"), key: "months_since_hire", numeric: true },
        { header: t("dashboard.hr.cohort_size"), key: "cohort_size", numeric: true },
        { header: t("dashboard.hr.active_count"), key: "active_count", numeric: true },
        {
            header: t("dashboard.hr.retention_rate"),
            key: "retention_rate",
            numeric: true,
            render: (r) => r.retention_rate ?? t("dashboard.hr.rate_no_value"),
        },
    ];

    return (
        <div>
            <Typography className="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3" variant="h4">
                {t("dashboard.hr.cohort_retention")}
            </Typography>
            <div className="overflow-x-auto">
                <table className="w-full text-left text-[11px]">
                    <caption className="sr-only">{t("dashboard.hr.cohort_retention")}</caption>
                    <thead className="sticky top-0 bg-slate-50 dark:bg-slate-800/80 text-slate-500 dark:text-slate-400 uppercase text-[9px] tracking-widest">
                        <tr>
                            {columns.map((col) => (
                                <th className="px-4 py-3 font-bold whitespace-nowrap" key={col.key} scope="col">
                                    {t(col.header)}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                        {chartData.length === 0 ? (
                            <tr>
                                <td className="px-4 py-8 text-center text-slate-400" colSpan={columns.length}>
                                    {t("common.no_data")}
                                </td>
                            </tr>
                        ) : (
                            chartData.map((row) => (
                                <tr className="hover:bg-slate-50 dark:hover:bg-slate-800/40" key={`${row.cohort_month}-${row.months_since_hire}`}>
                                    {columns.map((col) => (
                                        <td className="px-4 py-2.5 whitespace-nowrap" key={col.key}>
                                            {col.render ? col.render(row) : String(row[col.key] ?? "")}
                                        </td>
                                    ))}
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>
            <ChartTableTwin
                caption={t("dashboard.hr.cohort_retention")}
                columns={columns}
                rows={chartData}
                searchableKeys={["cohort_month"]}
            />
        </div>
    );
}
