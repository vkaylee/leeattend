import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { useMyPermissions } from "@/hooks/use-permissions";
import {
  type WorkPolicyBatchSimulationResponse,
  type WorkPolicyValidationResponse,
} from "@/lib/api/payroll";
import { payrollKeys } from "@/lib/query-keys";

import { useCloneWorkPolicyVersion } from "./use-clone-work-policy-version";
import { useCreateWorkPolicyGroup } from "./use-create-work-policy-group";
import { useWorkPolicyMembershipMutations } from "./use-work-policy-membership-mutations";
import { useWorkPolicyQueries } from "./use-work-policy-queries";
import { useWorkPolicyVersionMutations } from "./use-work-policy-version-mutations";
import { WorkPolicyCreateGroupForm } from "./work-policy-create-group-form";
import { WorkPolicyGroupList } from "./work-policy-group-list";
import { WorkPolicyMembershipsPanel } from "./work-policy-memberships-panel";
import { WorkPolicySimulationPanel } from "./work-policy-simulation-panel";
import { WorkPolicyVersionEditor } from "./work-policy-version-editor";
import { WorkPolicyVersionTabs } from "./work-policy-version-tabs";

interface PayrollSettingsSectionProps {
  onDirtyChange?: (isDirty: boolean) => void;
}

export default function PayrollSettingsSection({ onDirtyChange }: PayrollSettingsSectionProps) {
  const queryClient = useQueryClient();
  const { hasPermission } = useMyPermissions();

  const canManage = hasPermission("payroll:manage");
  const canSimulate = hasPermission("payroll:sensitive:read");

  const [selectedGroupId, setSelectedGroupId] = useState("");
  const [selectedVersionId, setSelectedVersionId] = useState("");
  const [isCreatingGroup, setIsCreatingGroup] = useState(false);
  const [newGroupCode, setNewGroupCode] = useState("");
  const [newGroupName, setNewGroupName] = useState("");
  const [newGroupDesc, setNewGroupDesc] = useState("");
  const [conflictMessage, setConflictMessage] = useState<string | null>(null);
  const [validationResult, setValidationResult] = useState<WorkPolicyValidationResponse | null>(null);
  const [simResult, setSimResult] = useState<WorkPolicyBatchSimulationResponse | null>(null);

  const {
    groups, isGroupsLoading, isGroupsError, activeGroupId, versions, activeVersion,
    memberships, isMembershipsLoading, references, relationshipOptions, relationshipLabels,
  } = useWorkPolicyQueries(selectedGroupId, selectedVersionId);

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: payrollKeys.workPolicyGroups() });
    if (activeGroupId) {
      void queryClient.invalidateQueries({ queryKey: payrollKeys.workPolicyVersions(activeGroupId) });
      void queryClient.invalidateQueries({ queryKey: payrollKeys.workPolicyMemberships(activeGroupId) });
    }
  };

  const createGroupMutation = useCreateWorkPolicyGroup({
    newGroupCode, newGroupName, newGroupDesc, references, invalidateAll,
    setIsCreatingGroup, setNewGroupCode, setNewGroupName, setNewGroupDesc,
    setSelectedGroupId, setSelectedVersionId,
  });

  const cloneVersionMutation = useCloneWorkPolicyVersion({
    invalidateAll, setConflictMessage, setSelectedGroupId, setSelectedVersionId, setValidationResult,
  });

  const { patchVersionMutation, validateMutation, publishMutation, simulateMutation } = useWorkPolicyVersionMutations({
    activeGroupId, activeVersion, invalidateAll, onDirtyChange, setConflictMessage, setSimResult, setValidationResult,
  });

  const { assignMembershipMutation, transferMembershipMutation } = useWorkPolicyMembershipMutations(activeGroupId, invalidateAll);

  return (
    <div className="space-y-6" data-testid="payroll-settings-section">
      {isCreatingGroup ? (
        <WorkPolicyCreateGroupForm
          code={newGroupCode}
          description={newGroupDesc}
          isSubmitDisabled={createGroupMutation.isPending || references.overtimeVersions.length === 0}
          name={newGroupName}
          onCancel={() => { setIsCreatingGroup(false); }}
          onCodeChange={setNewGroupCode}
          onDescriptionChange={setNewGroupDesc}
          onNameChange={setNewGroupName}
          onSubmit={() => { createGroupMutation.mutate(); }}
        />
      ) : null}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="lg:col-span-4">
          <WorkPolicyGroupList
            canManage={canManage}
            groups={groups}
            isError={isGroupsError}
            isLoading={isGroupsLoading}
            onCloneLatest={(group) => { cloneVersionMutation.mutate(group); }}
            onCreateGroup={() => { setIsCreatingGroup(true); }}
            onSelectGroup={(id) => {
              setSelectedGroupId(id);
              setSelectedVersionId("");
              setValidationResult(null);
              setSimResult(null);
              setConflictMessage(null);
            }}
            selectedGroupId={activeGroupId}
          />
        </div>

        <div className="space-y-6 lg:col-span-8">
          <WorkPolicyVersionTabs
            activeVersion={activeVersion}
            onSelect={(id) => {
              setSelectedVersionId(id);
              setValidationResult(null);
              setSimResult(null);
              setConflictMessage(null);
            }}
            versions={versions}
          />

          {activeVersion ? (
            <>
              <WorkPolicyVersionEditor
                canManage={canManage}
                conflictMessage={conflictMessage}
                isPublishing={publishMutation.isPending}
                isSaving={patchVersionMutation.isPending}
                isValidating={validateMutation.isPending}
                onDirtyChange={onDirtyChange}
                onPublish={(autoClose) => { publishMutation.mutate(autoClose); }}
                onReload={() => {
                  setConflictMessage(null);
                  invalidateAll();
                }}
                onSaveDraft={(fields) => { patchVersionMutation.mutate(fields); }}
                onValidate={() => { validateMutation.mutate(); }}
                references={references}
                validation={validationResult}
                version={activeVersion}
              />

              <WorkPolicySimulationPanel
                canSimulate={canSimulate}
                defaultRelationshipIds={memberships.map((m) => m.employment_relationship_id)}
                isRunning={simulateMutation.isPending}
                onRunSimulation={(year, month, relationshipIds) => {
                  simulateMutation.mutate({ year, month, relationshipIds });
                }}
                relationshipLabels={relationshipLabels}
                result={simResult}
              />

              <WorkPolicyMembershipsPanel
                allGroups={groups}
                canManage={canManage}
                currentGroupId={activeGroupId}
                isAssigning={assignMembershipMutation.isPending}
                isLoading={isMembershipsLoading}
                isTransferring={transferMembershipMutation.isPending}
                memberships={memberships}
                onAssign={(payload) => { assignMembershipMutation.mutate(payload); }}
                onTransfer={(payload) => { transferMembershipMutation.mutate(payload); }}
                relationshipOptions={relationshipOptions}
              />
            </>
          ) : null}
        </div>
      </div>
    </div>
  );
}
