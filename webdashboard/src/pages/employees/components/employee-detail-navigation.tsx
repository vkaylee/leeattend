import { createElement, useMemo } from "react";
import { useTranslation } from "react-i18next";

import { EMPLOYEE_DRAWER_TAB_CONFIG, type DetailTabType } from "@/components/features/employees/drawer-header";
import Button from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface EmployeeDetailNavigationProps {
  activeDetailTab: DetailTabType;
  onTabChange: (tab: DetailTabType) => void;
}

export function EmployeeDetailNavigation({ activeDetailTab, onTabChange }: EmployeeDetailNavigationProps) {
  const { t } = useTranslation();
  const tabs = useMemo(
    () => EMPLOYEE_DRAWER_TAB_CONFIG.map((tab) => ({ id: tab.id, label: t(tab.i18nKey), icon: tab.icon })),
    [t]
  );
  return (
  <div className="sticky top-0 z-30 -mx-4 sm:-mx-6 px-4 sm:px-6 py-2 bg-slate-50/90 dark:bg-slate-950/90 backdrop-blur-md border-b border-slate-200 dark:border-slate-800">
    <div className="flex items-center gap-1.5 overflow-x-auto no-scrollbar scroll-smooth">
      {tabs.map((tab) => {
        const isTabActive = activeDetailTab === tab.id;
        return (
          <Button
            aria-selected={isTabActive}
            className={cn(
              "flex items-center gap-2 h-auto py-2.5 px-4 rounded-xl text-xs font-bold uppercase tracking-wider transition-all whitespace-nowrap cursor-pointer shrink-0 shadow-none border",
              isTabActive
                ? "bg-white dark:bg-slate-900 text-primary-600 dark:text-primary-400 border-slate-200 dark:border-slate-700 shadow-sm"
                : "bg-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800/50 border-transparent"
            )}
            data-testid={`tab-${tab.id}`}
            key={tab.id}
            onClick={() => { onTabChange(tab.id); }}
            role="tab"
            type="button"
            variant="ghost"
          >
            {createElement(tab.icon, {
              size: 14,
              className: isTabActive ? "text-primary-600 dark:text-primary-400" : "opacity-60",
            })}
            <span>{tab.label}</span>
          </Button>
  );
          })}
        </div>
      </div>

  );
}
