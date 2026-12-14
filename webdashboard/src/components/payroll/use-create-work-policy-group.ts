import type { Dispatch, SetStateAction } from "react";

import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { useToast } from "@/components/ui/toast";
import { createWorkPolicyGroup } from "@/lib/api/payroll";

import type { ReferenceOptions } from "./work-policy-fieldset-types";

interface Options {
  invalidateAll: () => void;
  newGroupCode: string;
  newGroupDesc: string;
  newGroupName: string;
  references: ReferenceOptions;
  setIsCreatingGroup: Dispatch<SetStateAction<boolean>>;
  setNewGroupCode: Dispatch<SetStateAction<string>>;
  setNewGroupDesc: Dispatch<SetStateAction<string>>;
  setNewGroupName: Dispatch<SetStateAction<string>>;
  setSelectedGroupId: Dispatch<SetStateAction<string>>;
  setSelectedVersionId: Dispatch<SetStateAction<string>>;
}

export function useCreateWorkPolicyGroup({
  newGroupCode, newGroupName, newGroupDesc, references, invalidateAll,
  setIsCreatingGroup, setNewGroupCode, setNewGroupName, setNewGroupDesc,
  setSelectedGroupId, setSelectedVersionId,
}: Options) {
  const { t } = useTranslation();
  const toast = useToast();
  const createGroupMutation = useMutation({
    mutationFn: () =>
      createWorkPolicyGroup({
        code: newGroupCode.trim().toUpperCase(),
        name: newGroupName.trim(),
        description: newGroupDesc.trim() || null,
        effective_from: new Date().toISOString().slice(0, 10),
        minutes_per_credit: 480,
        work_unit_minutes: 1,
        rounding_policy: "none",
        early_arrival_strategy: "clamp",
        late_arrival_grace_minutes: 0,
        early_ot_enabled: false,
        early_ot_qualification_grace_minutes: 0,
        break_auto_deduct: true,
        break_is_overtime: false,
        ot_aggregation_mode: "aggregate",
        pay_method: "monthly",
        monthly_denominator: "fixed",
        monthly_standard_days: "22",
        paid_leave_credit_mode: "standard_day",
        overtime_policy_version_id: references.overtimeVersions.at(0)?.id ?? "",
      }),
    onSuccess: (created) => {
      setIsCreatingGroup(false);
      setNewGroupCode("");
      setNewGroupName("");
      setNewGroupDesc("");
      setSelectedGroupId(created.group_id);
      setSelectedVersionId(created.id);
      invalidateAll();
      toast.success(t("common.success"));
    },
    onError: (err: Error) => { toast.error(err.message); },
  });

  return createGroupMutation;
}
