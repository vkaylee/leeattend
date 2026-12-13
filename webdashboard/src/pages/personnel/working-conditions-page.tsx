import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useSearch } from "@tanstack/react-router";
import { CheckCircle2, DollarSign, HeartHandshake, Plus, Users, X, XCircle } from "lucide-react";
import React, { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";

import type { WorkingConditionWithEmployee } from "@/lib/api/employee-conditions";

import WorkingConditionFormModal from "@/components/features/employees/working-condition-form-modal";
import { WorkingConditionsFilters } from "@/components/features/personnel/working-conditions-filters";
import { WorkingConditionsTable } from "@/components/features/personnel/working-conditions-table";
import Button from "@/components/ui/button";
import { PageContainer } from "@/components/ui/page-container";
import { PageHeader } from "@/components/ui/page-header";
import { useToast } from "@/components/ui/toast";
import { Typography } from "@/components/ui/typography";
import { useConfirm } from "@/hooks/use-confirm";
import { useOrganizationWorkingConditions } from "@/hooks/use-employees";
import {
  deleteWorkingCondition,
  fetchConditionTypes,
  type ConditionTypeDefinition,
} from "@/lib/api";
import { createQueryKey } from "@/lib/query-keys";


function conditionDisplayName(condition: WorkingConditionWithEmployee, typeDefs: ConditionTypeDefinition[], language: string) {
  const definition = typeDefs.find((item) => item.code === condition.type.toUpperCase());
  const currentName = definition?.name_i18n[language] ?? "";
  return currentName === "" ? definition?.name_i18n.en ?? condition.type : currentName;
}

function matchesConditionSearch(condition: WorkingConditionWithEmployee, search: string, typeDefs: ConditionTypeDefinition[], language: string) {
  const query = search.toLowerCase();
  const displayName = conditionDisplayName(condition, typeDefs, language);
  return !search || condition.employee_name.toLowerCase().includes(query)
    || (condition.employee_code?.toLowerCase().includes(query) ?? false)
    || condition.type.toLowerCase().includes(query) || displayName.toLowerCase().includes(query);
}

function matchesPaymentFilter(condition: WorkingConditionWithEmployee, paymentFilter: string) {
  return paymentFilter === "all" || (paymentFilter === "paid" && condition.is_paid)
    || (paymentFilter === "unpaid" && !condition.is_paid);
}

function WorkingConditionMetrics({ metrics }: { metrics: { total: number; active: number; paid: number; unpaid: number } }) {
  const { t } = useTranslation();
  const cards = [
    { key: "total", label: t("working_conditions.metrics.total", { defaultValue: "Tổng hồ sơ áp dụng" }), Icon: Users, header: "text-slate-400", value: "text-slate-800 dark:text-slate-100" },
    { key: "active", label: t("working_conditions.metrics.active", { defaultValue: "Đang hiệu lực" }), Icon: CheckCircle2, header: "text-emerald-500", value: "text-emerald-600 dark:text-emerald-400" },
    { key: "paid", label: t("working_conditions.metrics.paid", { defaultValue: "Có hưởng lương" }), Icon: DollarSign, header: "text-primary-500", value: "text-primary-600 dark:text-primary-400" },
    { key: "unpaid", label: t("working_conditions.metrics.unpaid", { defaultValue: "Không hưởng lương" }), Icon: XCircle, header: "text-slate-400", value: "text-slate-600 dark:text-slate-300" },
  ] as const;
  return (
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      {cards.map(({ key, label, Icon, header, value }) => (
        <div className="bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 p-5 rounded-3xl shadow-xs" key={key}>
          <div className={`flex items-center justify-between ${header} mb-2`}>
            <span className="text-[11px] font-bold uppercase tracking-wider">{label}</span>
            <Icon size={16} />
          </div>
          <Typography className={`text-2xl font-black ${value}`} variant="h3">{metrics[key]}</Typography>
        </div>
      ))}
    </div>
  );
}

export default function PersonnelWorkingConditionsPage() {
  const { t, i18n } = useTranslation();
  const searchParams = useSearch({ strict: false });
  const employeeFilter = searchParams.employeeId;
  const toast = useToast();
  const queryClient = useQueryClient();

  const { confirm, ConfirmationDialog } = useConfirm();
  const currentLang = i18n.language.split("-")[0];

  const [search, setSearch] = useState(searchParams.q ?? "");
  const [selectedType, setSelectedType] = useState<string>("all");
  const [paymentFilter, setPaymentFilter] = useState<string>("all");
  const [isModalOpen, setIsModalOpen] = useState(false);

  const { data: conditions = [], isLoading: isLoadingConditions } = useOrganizationWorkingConditions();

  const { data: typeDefs = [], isLoading: isLoadingTypes } = useQuery<ConditionTypeDefinition[]>({
    queryKey: createQueryKey("condition-types"),
    queryFn: () => fetchConditionTypes(false),
  });

  const deleteMutation = useMutation({
    mutationFn: async ({ employeeId, conditionId }: { employeeId: string; conditionId: string }) => {
      await deleteWorkingCondition(employeeId, conditionId);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: createQueryKey("working-conditions") });
      toast.success(
        t("working_conditions.delete_success", { defaultValue: "Đã xóa điều kiện làm việc thành công" })
      );
    },
    onError: (err: unknown) => {
      const error = err as Error;
      toast.error(error.message || "Không thể xóa điều kiện làm việc");
    },
  });

  const todayStr = useMemo(() => new Date().toISOString().split("T")[0], []);

  // Metrics
  const metrics = useMemo(() => {
    const total = conditions.length;
    const active = conditions.filter((c) => {
      const isStarted = c.start_date <= todayStr;
      const isNotEnded = !c.end_date || c.end_date >= todayStr;
      return isStarted && isNotEnded;
    }).length;
    const paid = conditions.filter((c) => c.is_paid).length;
    const unpaid = conditions.filter((c) => !c.is_paid).length;
    return { total, active, paid, unpaid };
  }, [conditions, todayStr]);

  // Filtering
  const filteredConditions = useMemo(() => {
    return conditions.filter((c) => {
      const matchSearch = matchesConditionSearch(c, search, typeDefs, currentLang);
      const matchType = selectedType === "all" || c.type.toUpperCase() === selectedType.toUpperCase();
      const matchPayment = matchesPaymentFilter(c, paymentFilter);

      const matchEmployee = !employeeFilter || c.employee_id === employeeFilter;
      return matchSearch && matchType && matchPayment && matchEmployee;
    });
  }, [conditions, search, selectedType, paymentFilter, typeDefs, currentLang, employeeFilter]);

  const handleDelete = async (condition: WorkingConditionWithEmployee) => {
    const isConfirmed = await confirm({
      title: t("working_conditions.delete_title", { defaultValue: "Xóa Điều kiện Làm việc" }),
      message: t("working_conditions.delete_confirm", {
        defaultValue: `Bạn có chắc chắn muốn xóa chế độ điều kiện làm việc này của nhân sự ${condition.employee_name} không?`,
      }),
      confirmLabel: t("common.delete", { defaultValue: "Xóa" }),
      cancelLabel: t("common.cancel", { defaultValue: "Hủy" }),
    });

    if (isConfirmed) {
      deleteMutation.mutate({
        employeeId: condition.employee_id,
        conditionId: condition.id,
      });
    }
  };



  const clearFilters = () => {
    setSearch("");
    setSelectedType("all");
    setPaymentFilter("all");
  };

  const isLoading = isLoadingConditions || isLoadingTypes;

  return (
    <PageContainer>
      <PageHeader
        actions={
          <div className="flex flex-wrap items-center gap-3">
            <Button
              className="font-bold text-xs shadow-sm tracking-wider uppercase h-10 px-5 rounded-2xl"
              icon={<Plus size={16} />}
              onClick={() => {
                setIsModalOpen(true);
              }}
              variant="secondary"
            >
              {t("working_conditions.actions.create", { defaultValue: "GÁN ĐIỀU KIỆN MỚI" })}
            </Button>
          </div>
        }
        icon={<HeartHandshake size={24} />}
        subtitle={t("working_conditions.subtitle", {
          defaultValue: "Quản lý tập trung các chế độ lao động đặc thù (con nhỏ, thai sản, độc hại, làm việc từ xa) toàn công ty",
        })}
        title={t("working_conditions.title", { defaultValue: "Quản lý Điều kiện Làm việc Đặc thù" })}
      />

      {!!employeeFilter && (
        <div className="flex items-center gap-2" data-testid="employee-filter-chip">
          <span className="rounded-full border border-primary-200 bg-primary-50 px-3 py-1 text-xs font-semibold text-primary-700 dark:border-primary-800 dark:bg-primary-950 dark:text-primary-300">
            {t("employees.details.filtered_employee", { defaultValue: "Đang lọc theo nhân viên" })}
          </span>
          <Link
            aria-label={t("common.clear_filter", { defaultValue: "Bỏ bộ lọc" })}
            className="rounded-full p-1 text-slate-500 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:hover:bg-slate-800"
            search={{}}
            to="/working-conditions"
          >
            <X aria-hidden size={14} />
          </Link>
        </div>
      )}

      <WorkingConditionMetrics metrics={metrics} />

      {/* ── Filters ──────────────────────────────────────────────────── */}
      <WorkingConditionsFilters
        onClearFilters={clearFilters}
        onPaymentFilterChange={setPaymentFilter}
        onSearchChange={setSearch}
        onTypeChange={setSelectedType}
        paymentFilter={paymentFilter}
        search={search}
        selectedType={selectedType}
        typeDefs={typeDefs}
      />

      {/* ── Table Container ─────────────────────────────────────────── */}
      <div className="bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 rounded-2xl sm:rounded-[2.5rem] shadow-xs overflow-hidden relative min-h-[400px]">
        <WorkingConditionsTable
          conditions={filteredConditions}
          isLoading={isLoading}
          onClearFilters={clearFilters}
          onDelete={handleDelete}
          paymentFilter={paymentFilter}
          search={search}
          selectedType={selectedType}
          typeDefs={typeDefs}
        />
      </div>

      {/* ── Dual-Mode Working Condition Form Modal ─────────────────── */}
      {isModalOpen ? (
        <WorkingConditionFormModal isOpen={isModalOpen}
        onClose={() => {
          setIsModalOpen(false);
        }}  />
      ) : null}

      <ConfirmationDialog />
    </PageContainer>
  );
}
