import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate, useParams, useSearch } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import type { DetailTabType } from "@/components/features/employees/drawer-header";

import { DrawerTabContent } from "@/components/features/employees/employee-detail-content";
import { useEmployeeDetail } from "@/components/features/employees/hooks/use-employee-detail";
import Button from "@/components/ui/button";
import { Typography } from "@/components/ui/typography";
import { useDateTimeFormatter } from "@/hooks/use-datetime";
import { useDepartments } from "@/hooks/use-departments";
import {
  fetchEmployee,
  fetchEmployeeDepartmentHistory,
} from "@/lib/api";
import { createQueryKey } from "@/lib/query-keys";

import { EmployeeDetailHero } from "./components/employee-detail-hero";
import { EmployeeDetailNavigation } from "./components/employee-detail-navigation";
import { EmployeeOverlays } from "./components/employee-overlays";
import { useEmployeesModals } from "./hooks/use-employees-modals";


export default function EmployeeDetailPage() {
  const { t } = useTranslation();

  const { formatDate } = useDateTimeFormatter();
  const params: { employeeId?: string } = useParams({ strict: false });
  const search: { tab?: DetailTabType } = useSearch({ strict: false });
  const navigate = useNavigate();

  const employeeId = params.employeeId ?? "";
  const modals = useEmployeesModals();

  // Active tab state synced with search param ?tab=
  const [localTab, setLocalTab] = useState<DetailTabType>(() => search.tab ?? "profile");
  const activeDetailTab = search.tab ?? localTab;

  const handleTabChange = (tabId: DetailTabType) => {
    setLocalTab(tabId);
    void navigate({
      search: (prev: Record<string, unknown>) => ({ ...prev, tab: tabId }) as never,
      replace: true,
    });
  };

  const { data: employee, isLoading, error, refetch } = useQuery({
    enabled: Boolean(employeeId),
    queryKey: createQueryKey("employee", employeeId),
    queryFn: () => fetchEmployee(employeeId),
  });

  const refreshEmployee = () => {
    void refetch();
  };

  const {
    activeEmployment,
    linkedUser,
    locations,
    scrollRef,
  } = useEmployeeDetail({
    employee: employee ?? null,
    isOpen: true,
  });

  const { data: departments } = useDepartments();

  const { data: deptHistory } = useQuery({
    enabled: Boolean(employeeId),
    queryKey: createQueryKey("deptHistory", employeeId),
    queryFn: () => fetchEmployeeDepartmentHistory(employeeId),
  });

  if (isLoading) {
    return (
      <div className="space-y-6 pb-20 animate-pulse">
        <div className="h-8 w-48 bg-slate-200 dark:bg-slate-800 rounded-xl" />
        <div className="h-44 bg-slate-200 dark:bg-slate-800 rounded-3xl" />
        <div className="h-12 bg-slate-200 dark:bg-slate-800 rounded-2xl" />
        <div className="h-96 bg-slate-200 dark:bg-slate-800 rounded-3xl" />
      </div>
    );
  }

  if (error || !employee) {
    return (
      <div className="flex flex-col items-center justify-center p-12 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 space-y-4">
        <Typography className="text-xl font-bold text-slate-800 dark:text-slate-100" variant="h3">
          {t("employees.not_found", "Không tìm thấy thông tin nhân sự")}
        </Typography>
        <Link to="/employees">
          <Button icon={<ArrowLeft size={16} />} variant="outline">
            {t("common.back_to_list", "Quay lại danh sách")}
          </Button>
        </Link>
      </div>
    );
  }

  return (
    <div className="space-y-6 pb-24 animate-in fade-in duration-500">
      <EmployeeDetailHero employee={employee} linkedUser={linkedUser} openModal={modals.openModal} />
      <EmployeeDetailNavigation activeDetailTab={activeDetailTab} onTabChange={handleTabChange} />

      {/* ── Full-Width Tab Content Organization ───────────────────────── */}
      <div
        aria-labelledby={`tab-${activeDetailTab}`}
        className="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-6 sm:p-10 shadow-xs min-h-[500px]"
        id={`tabpanel-${activeDetailTab}`}
        ref={scrollRef}
        role="tabpanel"
      >
        <DrawerTabContent activeDetailTab={activeDetailTab}
        activeEmployment={activeEmployment}
        departments={departments}
        deptHistory={deptHistory}
        employee={employee}
        formatDate={formatDate}
        linkedUser={linkedUser}
        locations={locations}
        onEdit={() => { modals.openModal({ type: "edit", employee }); }}
        onEmployeeUpdate={() => { void refetch(); }}
        onRehire={() => { modals.openModal({ type: "rehire", employee }); }}
        onTerminate={() => { modals.openModal({ type: "terminate", employee }); }}
        onTransfer={(deptId) => {
          modals.setSelectedDeptId(deptId);
          modals.openModal({ type: "transfer", employee, departmentId: deptId });
        }}
        t={t}  />
      </div>

      {/* ── Unified Overlays (Modals) ──────────────────────────────── */}
      <EmployeeOverlays
        activeEmploymentId={activeEmployment?.id ?? null}
        activeModal={modals.activeModal}
        closeModal={modals.closeModal}
        departments={departments}
        onEmployeeRefresh={refreshEmployee}
        selectedDeptId={modals.selectedDeptId}
        setSelectedDeptId={modals.setSelectedDeptId}
      />
    </div>
  );
}
