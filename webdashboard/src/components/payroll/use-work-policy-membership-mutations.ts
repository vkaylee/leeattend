import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { useToast } from "@/components/ui/toast";
import { createWorkPolicyMembership, transferWorkPolicyMembership } from "@/lib/api/payroll";

export function useWorkPolicyMembershipMutations(activeGroupId: string, invalidateAll: () => void) {
  const { t } = useTranslation();
  const toast = useToast();
  const assignMembershipMutation = useMutation({
    mutationFn: (payload: { effective_from: string; effective_to?: string | null; employment_relationship_id: string }) =>
      createWorkPolicyMembership(activeGroupId, payload),
    onSuccess: () => { invalidateAll(); toast.success(t("common.success")); },
    onError: (err: Error) => { toast.error(err.message); },
  });

  const transferMembershipMutation = useMutation({
    mutationFn: (payload: { effective_date: string; employment_relationship_id: string; target_group_id: string }) =>
      transferWorkPolicyMembership(payload),
    onSuccess: () => { invalidateAll(); toast.success(t("common.success")); },
    onError: (err: Error) => { toast.error(err.message); },
  });

  return { assignMembershipMutation, transferMembershipMutation };
}
