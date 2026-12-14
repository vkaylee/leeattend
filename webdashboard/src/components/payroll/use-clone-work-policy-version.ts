import type { Dispatch, SetStateAction } from "react";

import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { useToast } from "@/components/ui/toast";
import { createWorkPolicyVersion, type WorkPolicyGroupSummary, type WorkPolicyValidationResponse } from "@/lib/api/payroll";

interface Options {
  invalidateAll: () => void;
  setConflictMessage: Dispatch<SetStateAction<string | null>>;
  setSelectedGroupId: Dispatch<SetStateAction<string>>;
  setSelectedVersionId: Dispatch<SetStateAction<string>>;
  setValidationResult: Dispatch<SetStateAction<WorkPolicyValidationResponse | null>>;
}

export function useCloneWorkPolicyVersion({ invalidateAll, setConflictMessage, setSelectedGroupId, setSelectedVersionId, setValidationResult }: Options) {
  const { t } = useTranslation();
  const toast = useToast();
  const cloneVersionMutation = useMutation({
    mutationFn: (group: WorkPolicyGroupSummary) => {
      const sourceId = group.latest_draft?.id ?? group.current_published?.id;
      return createWorkPolicyVersion(group.id, { clone_from_version_id: sourceId });
    },
    onSuccess: (created) => {
      setSelectedGroupId(created.group_id);
      setSelectedVersionId(created.id);
      setValidationResult(null);
      setConflictMessage(null);
      invalidateAll();
      toast.success(t("common.success"));
    },
    onError: (err: Error) => { toast.error(err.message); },
  });

  return cloneVersionMutation;
}
