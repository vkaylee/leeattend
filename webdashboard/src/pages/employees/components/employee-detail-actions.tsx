import { ArrowLeftRight, Pencil, Trash2, UserPlus } from "lucide-react";
import { useTranslation } from "react-i18next";

import type { Employee } from "@/lib/api";

import PermissionGate from "@/components/common/permission-gate";
import Button from "@/components/ui/button";

import type { EmployeeModalState } from "../types/employee-modals";

interface EmployeeDetailActionsProps {
  employee: Employee;
  isActive: boolean;
  openModal: (modal: EmployeeModalState) => void;
}

export function EmployeeDetailActions({ employee, isActive, openModal }: EmployeeDetailActionsProps) {
  const { t } = useTranslation();
  return (
  <div className="flex flex-wrap items-center gap-2.5 pt-4 lg:pt-0 border-t lg:border-t-0 border-slate-100 dark:border-slate-800">
    <PermissionGate permission="employees:update">
      <Button
        className="h-10 text-xs font-bold"
        data-testid="edit-employee-btn"
        icon={<Pencil size={14} />}
        onClick={() => {
          openModal({ type: "edit", employee });
        }}
        variant="outline"
      >
        {t("employees.details.edit_profile", "Sửa thông tin")}
      </Button>

      <Button
        className="h-10 text-xs font-bold"
        data-testid="transfer-employee-btn"
        icon={<ArrowLeftRight size={14} />}
        onClick={() => {
          openModal({ type: "transfer", employee });
        }}
        variant="outline"
      >
        {t("employees.details.transfer", "Chuyển phòng ban")}
      </Button>

      {isActive ? (
        <Button
          className="h-10 text-xs font-bold text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/50 hover:bg-rose-50 dark:hover:bg-rose-950"
          data-testid="terminate-employee-btn"
          icon={<Trash2 size={14} />}
          onClick={() => {
            openModal({ type: "terminate", employee });
          }}
          variant="outline"
        >
          {t("employees.details.terminate", "Thôi việc")}
        </Button>
      ) : (
        <Button
          className="h-10 text-xs font-bold"
          data-testid="rehire-employee-btn"
          icon={<UserPlus size={14} />}
          onClick={() => {
            openModal({ type: "rehire", employee });
          }}
          variant="primary"
        >
          {t("employees.details.rehire", "Tuyển dụng lại")}
        </Button>
      )}
    </PermissionGate>
  </div>
  );
}
