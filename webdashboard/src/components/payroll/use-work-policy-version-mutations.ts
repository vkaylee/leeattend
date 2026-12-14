import type { Dispatch, SetStateAction } from "react";

import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { useToast } from "@/components/ui/toast";
import { patchWorkPolicyVersion, publishWorkPolicyVersion, simulateWorkPolicyVersionBatch, validateWorkPolicyVersion, type WorkPolicyBatchSimulationResponse, type WorkPolicyValidationResponse, type WorkPolicyVersion, type WorkPolicyVersionFields } from "@/lib/api/payroll";

class MissingWorkPolicyVersionError extends Error {
  constructor() {
    super("No work policy version is selected.");
    this.name = "MissingWorkPolicyVersionError";
  }
}

function selectedVersion(version: WorkPolicyVersion | null | undefined): WorkPolicyVersion {
  if (!version) throw new MissingWorkPolicyVersionError();
  return version;
}

interface Options {
  activeGroupId: string;
  activeVersion: WorkPolicyVersion | null | undefined;
  invalidateAll: () => void;
  onDirtyChange?: (isDirty: boolean) => void;
  setConflictMessage: Dispatch<SetStateAction<string | null>>;
  setSimResult: Dispatch<SetStateAction<WorkPolicyBatchSimulationResponse | null>>;
  setValidationResult: Dispatch<SetStateAction<WorkPolicyValidationResponse | null>>;
}

export function useWorkPolicyVersionMutations({ activeGroupId, activeVersion, invalidateAll, onDirtyChange, setConflictMessage, setSimResult, setValidationResult }: Options) {
  const { t } = useTranslation();
  const toast = useToast();
  const patchVersionMutation = useMutation({
    mutationFn: (fields: WorkPolicyVersionFields) => {
      const version = selectedVersion(activeVersion);
      return patchWorkPolicyVersion(activeGroupId, version.id, {
        ...fields,
        expected_row_version: version.row_version,
      });
    },
    onSuccess: () => {
      setConflictMessage(null);
      setValidationResult(null);
      onDirtyChange?.(false);
      invalidateAll();
      toast.success(t("common.success"));
    },
    onError: (err: Error & { status?: number }) => {
      if (err.status === 409 || err.message.toLowerCase().includes("conflict")) {
        setConflictMessage(t("payroll.work_policies.conflict_409", "This draft was modified concurrently. Reload the latest version before saving."));
      } else {
        toast.error(err.message);
      }
    },
  });

  const validateMutation = useMutation({
    mutationFn: () => validateWorkPolicyVersion(activeGroupId, selectedVersion(activeVersion).id),
    onSuccess: (res) => { setValidationResult(res); },
    onError: (err: Error) => { toast.error(err.message); },
  });

  const publishMutation = useMutation({
    mutationFn: (autoClosePrevious: boolean) => {
      const version = selectedVersion(activeVersion);
      const idemKey = `pub-${version.id}-v${version.row_version}`;
      return publishWorkPolicyVersion(
        activeGroupId,
        version.id,
        { expected_row_version: version.row_version, auto_close_previous: autoClosePrevious, idempotency_key: idemKey },
        idemKey,
      );
    },
    onSuccess: () => {
      setConflictMessage(null);
      setValidationResult(null);
      invalidateAll();
      toast.success(t("payroll.work_policies.published_success", "Work policy version published."));
    },
    onError: (err: Error & { status?: number }) => {
      if (err.status === 409 || err.message.toLowerCase().includes("conflict")) {
        setConflictMessage(t("payroll.work_policies.publish_conflict", "Publish blocked due to version conflict, date overlap, or locked payroll period."));
      } else {
        toast.error(err.message);
      }
    },
  });

  const simulateMutation = useMutation({
    mutationFn: ({ month, relationshipIds, year }: { month: number; relationshipIds: string[]; year: number }) =>
      simulateWorkPolicyVersionBatch(activeGroupId, selectedVersion(activeVersion).id, {
        year,
        month,
        employment_relationship_ids: relationshipIds,
      }),
    onSuccess: (res) => { setSimResult(res); },
    onError: (err: Error) => { toast.error(err.message); },
  });

  return { patchVersionMutation, validateMutation, publishMutation, simulateMutation };
}
