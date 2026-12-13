import { ArrowUpDown, ChevronDown, ChevronUp } from "lucide-react";
import React, { useMemo, useCallback } from "react";
import { useTranslation } from "react-i18next";

import type { NavigableListColumn } from "@/components/common/navigable-list";

import StatusBadge from "@/components/ui/status-badge";

import type { Employee, Department } from "../../../lib/api/types";
import type { EmployeeModalState } from "../types/employee-modals";
import type { SortKey, SortDir } from "./use-employees-page";

import { EmployeeRowActions } from "../components/employee-row-actions";
import { DepartmentCell, HireDateCell, SelectionCell, SelectionHeader } from "../components/employee-selection-cells";
import { DepartmentFilterHeader, EmployeeNameCell, StatusFilterHeader } from "../components/employee-table-subcomponents";
interface UseEmployeeColumnsProps {
  departments: Department[] | undefined;
  filterDeptIds: string[];
  filterStatus: string;
  formatDate?: (date: string) => string;
  isAllSelected?: boolean;
  onOpenModal?: (modal: EmployeeModalState) => void;
  onSelectEmployee?: (emp: Employee) => void;
  onToggleSelectAll?: () => void;
  onToggleSelectRow?: (id: string) => void;
  selectedRowIds?: string[];
  setFilterDeptIds: (ids: string[]) => void;
  setFilterStatus: (status: string) => void;
  sortDir: SortDir;
  sortKey: SortKey | null;
  toggleDeptFilter: (id: string) => void;
  toggleSort: (key: SortKey) => void;
}

export const useEmployeeColumns = ({
  departments,
  filterDeptIds,
  filterStatus,
  formatDate,
  isAllSelected,
  onOpenModal,
  onSelectEmployee,
  onToggleSelectAll,
  onToggleSelectRow,
  selectedRowIds,
  setFilterDeptIds,
  setFilterStatus,
  sortDir,
  sortKey,
  toggleDeptFilter,
  toggleSort,
}: UseEmployeeColumnsProps) => {
  const { t } = useTranslation();

  const renderSortIcon = useCallback((col: SortKey) => {
    if (sortKey !== col)
      return <ArrowUpDown className="opacity-0 group-hover:opacity-50 transition-opacity ml-1" size={10} />;
    return sortDir === "asc" ? (
      <ChevronUp className="text-primary-600 dark:text-primary-400 ml-1" size={10} />
    ) : (
      <ChevronDown className="text-primary-600 dark:text-primary-400 ml-1" size={10} />
    );
  }, [sortKey, sortDir]);

  const columns: NavigableListColumn<Employee>[] = useMemo(() => [
    ...(onToggleSelectRow ? [{
      cellClassName: "py-6 pl-4 w-10",
      header: <SelectionHeader checked={isAllSelected} label={t("common.select_all", "Chọn tất cả")} onChange={onToggleSelectAll} />,
      headerClassName: "pl-4 w-10",
      key: "select",
      render: (emp: Employee) => <SelectionCell employee={emp} onToggle={onToggleSelectRow} selectedRowIds={selectedRowIds} />,
    }] : []),
    {
      render: (emp) => (
        <EmployeeNameCell employee={emp} />
      ),
      cellClassName: "py-6",
      header: <span className="inline-flex items-center">{t("employees.table.name")}{renderSortIcon("name")}</span>,
      key: "name",
      onHeaderClick: () => { toggleSort("name"); },
    },
    {
      render: (emp) => (
        <span className="font-mono font-bold text-[10px] text-slate-500 dark:text-slate-400 uppercase tracking-tight">
          {emp.employee_id_number}
        </span>
      ),
      cellClassName: "py-6",
      header: <span className="inline-flex items-center">{t("employees.form.employee_id")}{renderSortIcon("id")}</span>,
      key: "id",
      onHeaderClick: () => { toggleSort("id"); },
    },
    {
      render: (emp) => <DepartmentCell employee={emp} />,
      cellClassName: "py-6",
      header: (
        <span className="inline-flex items-center gap-2">
          <span className="inline-flex items-center">
            {t("common.department")}{renderSortIcon("department")}
          </span>
          <DepartmentFilterHeader
            departments={departments}
            filterDeptIds={filterDeptIds}
            setFilterDeptIds={setFilterDeptIds}
            toggleDeptFilter={toggleDeptFilter}
          />
        </span>
      ),
      key: "department",
      onHeaderClick: () => { toggleSort("department"); },
    },
    {
      render: (emp) => (
        emp.job_title ? (
          <span className="text-xs font-semibold text-slate-700 dark:text-slate-300 truncate block max-w-[160px]">
            {emp.job_title}
          </span>
        ) : (
          <span className="text-slate-300 dark:text-slate-600">—</span>
        )
      ),
      cellClassName: "py-6",
      header: <span>{t("employees.job_title", "Chức danh")}</span>,
      key: "job_title",
    },
    {
      render: (emp) => <HireDateCell date={emp.hire_date} formatDate={formatDate} />,
      cellClassName: "py-6",
      header: <span>{t("employees.table.hire_date", "Ngày vào làm")}</span>,
      key: "hire_date",
    },
    {
      render: (emp) => (
        <StatusBadge variant={emp.active_employment_id ? "success" : "neutral"}>
          {emp.active_employment_id ? t("employees.table.active").toUpperCase() : t("employees.table.terminated").toUpperCase()}
        </StatusBadge>
      ),
      cellClassName: "py-6 text-center",
      header: (
        <span className="inline-flex items-center gap-2">
          <span>{t("employees.table.status")}</span>
          <StatusFilterHeader
            filterStatus={filterStatus}
            setFilterStatus={setFilterStatus}
          />
        </span>
      ),
      headerClassName: "text-center",
      key: "status",
    },
    {
      render: (emp) => (
        <EmployeeRowActions
          employee={emp}
          onOpenModal={onOpenModal}
          onSelect={(selected) => { onSelectEmployee?.(selected); }}
        />
      ),
      cellClassName: "py-6 text-right pr-4",
      header: <span className="sr-only">{t("common.actions", "Thao tác")}</span>,
      headerClassName: "text-right pr-4",
      key: "actions",
    },
  ], [
    renderSortIcon,
    t,
    filterDeptIds,
    filterStatus,
    departments,
    toggleSort,
    setFilterDeptIds,
    setFilterStatus,
    toggleDeptFilter,
    formatDate,
    isAllSelected,
    onOpenModal,
    onSelectEmployee,
    onToggleSelectAll,
    onToggleSelectRow,
    selectedRowIds,
  ]);
  return columns;
};
