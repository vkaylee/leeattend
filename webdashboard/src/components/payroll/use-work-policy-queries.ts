import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";

import { fetchEmployeeRelationships, fetchEmployees } from "@/lib/api/employees";
import { fetchWorkPolicyGroups, fetchWorkPolicyGroupVersions, fetchWorkPolicyMemberships, fetchWorkPolicyReferenceOptions } from "@/lib/api/payroll";
import { createQueryKey, payrollKeys } from "@/lib/query-keys";

export function useWorkPolicyQueries(selectedGroupId: string, selectedVersionId: string) {
  const { data: groups = [], isLoading: isGroupsLoading, isError: isGroupsError } = useQuery({
    queryKey: payrollKeys.workPolicyGroups(),
    queryFn: () => fetchWorkPolicyGroups(),
  });

  const activeGroupId = selectedGroupId || groups[0]?.id || "";

  const { data: versions = [] } = useQuery({
    queryKey: payrollKeys.workPolicyVersions(activeGroupId),
    queryFn: () => fetchWorkPolicyGroupVersions(activeGroupId),
    enabled: Boolean(activeGroupId),
  });

  const activeVersion = useMemo(() => {
    if (versions.length === 0) return null;
    return versions.find((v) => v.id === selectedVersionId) ?? versions[0];
  }, [versions, selectedVersionId]);

  const { data: memberships = [], isLoading: isMembershipsLoading } = useQuery({
    queryKey: payrollKeys.workPolicyMemberships(activeGroupId),
    queryFn: () => fetchWorkPolicyMemberships(activeGroupId),
    enabled: Boolean(activeGroupId),
  });

  const { data: references = { overtimeVersions: [], patterns: [], salaryComponents: [] } } = useQuery({
    queryKey: payrollKeys.workPolicyReferences(),
    queryFn: () => fetchWorkPolicyReferenceOptions(),
  });

  const { data: relationshipOptions = [] } = useQuery({
    queryKey: createQueryKey("work-policy-employee-relationships"),
    queryFn: async () => {
      const resp = await fetchEmployees(1, 100);
      const items = resp?.data ?? [];
      const resolved = await Promise.all(
        items.map(async (emp) => {
          try {
            const rels = await fetchEmployeeRelationships(emp.id);
            const active = rels.find((r) => r.status === "active") ?? rels.at(0);
            if (!active) return null;
            return { id: active.id, label: `${emp.employee_id_number} — ${emp.full_name}` };
          } catch {
            return null;
          }
        }),
      );
      return resolved.filter((o): o is { id: string; label: string } => o !== null);
    },
  });

  const relationshipLabels = useMemo(() => new Map(relationshipOptions.map((o) => [o.id, o.label])), [relationshipOptions]);

  return { groups, isGroupsLoading, isGroupsError, activeGroupId, versions, activeVersion, memberships, isMembershipsLoading, references, relationshipOptions, relationshipLabels };
}
