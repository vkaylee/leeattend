import React, { Suspense, lazy } from "react";
import { useTranslation } from "react-i18next";

import type { Department } from "../../../lib/api/types";
import type { EmployeeModalState } from "../types/employee-modals";
// Lazy-loaded overlays — only loaded when user triggers the action.
// This keeps the employees.lazy chunk under the 300 kB budget.
const EmployeeFormModal = lazy(() => import("@/components/features/employees/employee-form-modal"));
const AttendanceImportDialog = lazy(() => import("@/components/features/attendance/attendance-import-dialog"));
const EmployeeTerminationImportDialog = lazy(() => import("@/components/features/employees/employee-termination-import-dialog"));
const TransferEmployeeModal = lazy(() => import("@/components/features/employees/transfer-employee-modal"));
const TerminateEmployeeModal = lazy(() => import("@/components/features/employees/terminate-employee-modal"));
const RehireEmployeeModal = lazy(() => import("@/components/features/employees/rehire-employee-modal"));

const OverlayFallback = () => null;

interface EmployeeOverlaysProps {
  activeEmploymentId?: string | null;
  activeModal: EmployeeModalState;
  closeModal: () => void;
  departments: Department[] | undefined;
  onEmployeeRefresh?: () => void;
  selectedDeptId: string;
  setSelectedDeptId: (id: string) => void;
}
function EmploymentOverlays({ activeEmploymentId, activeModal, departments, handleClose, onEmployeeRefresh, selectedDeptId, setSelectedDeptId }: EmployeeOverlaysProps & { handleClose: () => void }) {
  return (
    <>
      <TransferOverlay activeModal={activeModal} departments={departments} handleClose={handleClose} onEmployeeRefresh={onEmployeeRefresh} selectedDeptId={selectedDeptId} setSelectedDeptId={setSelectedDeptId} />
      <TerminationOverlay activeEmploymentId={activeEmploymentId} activeModal={activeModal} handleClose={handleClose} onEmployeeRefresh={onEmployeeRefresh} />
      <RehireOverlay activeModal={activeModal} handleClose={handleClose} onEmployeeRefresh={onEmployeeRefresh} />
    </>
  );
}

type OverlayActionProps = Pick<EmployeeOverlaysProps, "activeModal" | "onEmployeeRefresh"> & { handleClose: () => void };

function TransferOverlay({ activeModal, departments, handleClose, onEmployeeRefresh, selectedDeptId, setSelectedDeptId }: OverlayActionProps & Pick<EmployeeOverlaysProps, "departments" | "selectedDeptId" | "setSelectedDeptId">) {
  const employee = activeModal?.type === "transfer" ? activeModal.employee : null;
  return (
    <Suspense fallback={<OverlayFallback />}>
      <TransferEmployeeModal departments={departments}
      employeeId={employee?.id ?? null}
      isOpen={activeModal?.type === "transfer"}
      onClose={handleClose}
      onSuccess={onEmployeeRefresh}
      selectedDeptId={selectedDeptId}
      setSelectedDeptId={setSelectedDeptId} />
    </Suspense>
  );
}

function TerminationOverlay({ activeEmploymentId, activeModal, handleClose, onEmployeeRefresh }: OverlayActionProps & Pick<EmployeeOverlaysProps, "activeEmploymentId">) {
  const employee = activeModal?.type === "terminate" ? activeModal.employee : null;
  return (
    <Suspense fallback={<OverlayFallback />}>
      <TerminateEmployeeModal activeEmploymentId={activeEmploymentId ?? employee?.active_employment_id ?? null}
      employeeId={employee?.id ?? null}
      isOpen={activeModal?.type === "terminate"}
      onClose={handleClose}
      onSuccess={onEmployeeRefresh} />
    </Suspense>
  );
}

function RehireOverlay({ activeModal, handleClose, onEmployeeRefresh }: OverlayActionProps) {
  const employee = activeModal?.type === "rehire" ? activeModal.employee : null;
  return (
    <Suspense fallback={<OverlayFallback />}>
      <RehireEmployeeModal employeeId={employee?.id ?? null}
      isOpen={activeModal?.type === "rehire"}
      onClose={handleClose}
      onSuccess={() => { onEmployeeRefresh?.(); }} />
    </Suspense>
  );
}

export function EmployeeOverlays(props: EmployeeOverlaysProps) {
  const { t } = useTranslation();
  const {
    activeModal,
    closeModal,
    setSelectedDeptId,
    onEmployeeRefresh,
  } = props;

  const editingEmployee = activeModal?.type === "edit" ? activeModal.employee : null;
  const importOpen = activeModal?.type === "import";
  const terminationImportOpen = activeModal?.type === "import-termination";

  const handleClose = () => {
    setSelectedDeptId("");
    closeModal();
  };
  return (
    <>
      <Suspense fallback={<OverlayFallback />}>
        {editingEmployee ? (
          <EmployeeFormModal
            editingEmployee={editingEmployee}
            isOpen
            onClose={handleClose}
            onSuccess={onEmployeeRefresh}
          />
        ) : null}
      </Suspense>

      <EmploymentOverlays {...props} handleClose={handleClose} />

      <Suspense fallback={<OverlayFallback />}>
        <AttendanceImportDialog
          customRequirements={[
            "Cột A (employee_code): Mã nhân viên (Bắt buộc)",
            "Cột B (full_name): Họ và tên (Bắt buộc)",
            "Cột C (hire_date): Ngày vào làm (VD: 2023-01-15)",
            "Cột D (department_name): Tên phòng ban",
          ]}
          endpoint="/employees/upload"
          isOpen={importOpen}
          onClose={handleClose}
          targetType="employee"
          title={t("employees.bulk_import_title")}
        />
      </Suspense>

      <Suspense fallback={<OverlayFallback />}>
        <EmployeeTerminationImportDialog isOpen={terminationImportOpen}
        onClose={handleClose}  />
      </Suspense>
    </>
  );
}
