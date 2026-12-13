import { ArrowLeftRight, Calendar, Clock, FileEdit, Inbox, Search, X } from "lucide-react";
import React from "react";
import { useTranslation } from "react-i18next";

import Button from "@/components/ui/button";
import { cn } from "@/lib/utils";

import type { useUnifiedInbox } from "../hooks/use-unified-inbox";
import type { ApprovalItemStatus, ApprovalType } from "../types/unified-approvals";

type InboxState = ReturnType<typeof useUnifiedInbox>;
type Translate = ReturnType<typeof useTranslation>["t"];

interface InboxFilterPanelProps {
  filter: InboxState["filter"];
  pendingCounts: InboxState["pendingCounts"];
  setFilter: InboxState["setFilter"];
  t: Translate;
}

function getTypeTabs(t: Translate, pendingCounts: InboxState["pendingCounts"]) {
  const typeTabs: {
    id: ApprovalType | "all";
    label: string;
    count: number;
    icon: React.ReactNode;
  }[] = [
    {
      id: "all",
      label: t("common.all", "Tất cả"),
      count: pendingCounts.all,
      icon: <Inbox className="h-4 w-4" />,
    },
    {
      id: "leave",
      label: t("approvals.tabs.leave", "Nghỉ phép"),
      count: pendingCounts.leave,
      icon: <Calendar className="h-4 w-4" />,
    },
    {
      id: "overtime",
      label: t("approvals.tabs.overtime", "Tăng ca"),
      count: pendingCounts.overtime,
      icon: <Clock className="h-4 w-4" />,
    },
    {
      id: "adjustment",
      label: t("approvals.tabs.adjustment", "Giải trình"),
      count: pendingCounts.adjustment,
      icon: <FileEdit className="h-4 w-4" />,
    },
    {
      id: "shift_swap",
      label: t("approvals.tabs.shift_swap", "Đổi ca"),
      count: pendingCounts.shift_swap,
      icon: <ArrowLeftRight className="h-4 w-4" />,
    },
  ];
  return typeTabs;
}

export function InboxFilterPanel({ t, pendingCounts, filter, setFilter }: InboxFilterPanelProps) {
  const typeTabs = getTypeTabs(t, pendingCounts);

  const statusTabs: { id: ApprovalItemStatus | "all"; label: string }[] = [
    { id: "pending", label: t("approvals.status.pending", "Chờ duyệt") },
    { id: "approved", label: t("approvals.status.approved", "Đã duyệt") },
    { id: "rejected", label: t("approvals.status.rejected", "Đã từ chối") },
    { id: "all", label: t("approvals.status.all_status", "Tất cả trạng thái") },
  ];

  return (
    <div className="space-y-4 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800/80 p-4 shadow-sm">
      {/* Type Category Tabs */}
      <div
        aria-label={t("approvals.type_tabs_label", "Loại yêu cầu")}
        className="flex items-center gap-2 overflow-x-auto pb-1 scrollbar-none"
        role="tablist"
      >
        {typeTabs.map((tab) => {
          const isActive = filter.type === tab.id;
          return (
            <Button
              aria-selected={isActive}
              className={cn(
                "flex items-center gap-2 px-3.5 py-2 rounded-2xl text-xs font-bold transition-all shrink-0",
                isActive
                  ? "bg-primary-600 text-white shadow-md"
                  : "bg-slate-100 dark:bg-slate-800/60 text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100"
              )}
              data-testid={`type-tab-${tab.id}`}
              key={tab.id}
              onClick={() => { setFilter({ type: tab.id }); }}
              role="tab"
              size="sm"
              variant="ghost"
            >
              {tab.icon}
              <span>{tab.label}</span>
              {tab.count > 0 && (
                <span
                  className={cn(
                    "px-1.5 py-0.2 rounded-full text-[10px] font-black",
                    isActive
                      ? "bg-white/20 text-white"
                      : "bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300"
                  )}
                >
                  {tab.count}
                </span>
              )}
            </Button>
          );
        })}
      </div>

      {/* Status Sub-filter and Search Input */}
      <div className="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 pt-2 border-t border-slate-100 dark:border-slate-800">
        {/* Status Tabs */}
        <div className="flex items-center gap-1.5 overflow-x-auto">
          {statusTabs.map((st) => {
            const isActive = filter.status === st.id;
            return (
              <Button
                className={cn(
                  "px-3 py-1.5 rounded-xl text-xs font-semibold transition-all",
                  isActive
                    ? "bg-slate-900 dark:bg-slate-100 text-white dark:text-slate-900 shadow-sm"
                    : "text-slate-500 hover:text-slate-800 dark:hover:text-slate-200"
                )}
                data-testid={`status-tab-${st.id}`}
                key={st.id}
                onClick={() => { setFilter({ status: st.id }); }}
                size="sm"
                variant="ghost"
              >
                {st.label}
              </Button>
            );
          })}
        </div>

        {/* Quick Search Input */}
        <div className="relative min-w-[240px] sm:w-72">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-slate-400" />
          <input
            aria-label={t("approvals.search_placeholder", "Tìm kiếm nhân sự, lý do...")}
            className="w-full h-9 pl-9 pr-8 rounded-xl bg-slate-50 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500"
            data-testid="inbox-search-input"
            onChange={(e) => { setFilter({ searchQuery: e.target.value }); }}
            placeholder={t(
              "approvals.search_placeholder",
              "Tìm kiếm nhân sự, lý do..."
            )}
            type="text"
            value={filter.searchQuery ?? ""}
          />
          {!!filter.searchQuery && (
            <Button
              aria-label={t("common.clear", "Xóa tìm kiếm")}
              className="absolute right-2 top-1/2 -translate-y-1/2 h-5 w-5 p-0 text-slate-400 hover:text-slate-600 rounded-full"
              onClick={() => { setFilter({ searchQuery: "" }); }}
              size="sm"
              variant="ghost"
            >
              <X className="h-3.5 w-3.5" />
            </Button>
          )}
        </div>
      </div>
    </div>
  );
}
