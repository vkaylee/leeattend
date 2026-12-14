import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";

import { fetchEmployeeContracts } from "@/lib/api/contracts";
import { fetchEmployees, fetchEmployeeEmployments } from "@/lib/api/employees";
import { createQueryKey } from "@/lib/query-keys";

interface PhaseSearch {
  employeeId?: string;
  limit?: number;
  page?: number;
  status?: string;
}

export function getEmploymentPhaseSearchValues(search: PhaseSearch) {
  return {
    selectedEmployeeId: search.employeeId ?? "",
    page: search.page ?? 1,
    limit: search.limit ?? 50,
    status: search.status ?? "",
  };
}

export function useEmploymentPhaseEmployeeData(selectedEmployeeId: string, selectedEmploymentId: string) {
  const { data: employeesResponse } = useQuery({
    queryKey: createQueryKey("employment-phase-employee-picker"),
    queryFn: () => fetchEmployees(1, 300),
  });
  const employees = useMemo(() => employeesResponse?.data ?? [], [employeesResponse?.data]);
  const { data: employments = [] } = useQuery({
    enabled: Boolean(selectedEmployeeId),
    queryKey: createQueryKey("employment-phase-employments", selectedEmployeeId),
    queryFn: () => fetchEmployeeEmployments(selectedEmployeeId),
  });
  const { data: contracts = [] } = useQuery({
    enabled: Boolean(selectedEmployeeId),
    queryKey: createQueryKey("employment-phase-contracts", selectedEmployeeId),
    queryFn: () => fetchEmployeeContracts(selectedEmployeeId),
  });
  const preferred = employments.find((employment) => employment.status === "active") ?? employments[0];
  const activeEmploymentId = selectedEmployeeId
    ? (employments.some((employment) => employment.id === selectedEmploymentId) ? selectedEmploymentId : preferred.id || "")
    : "";
  const selectedContracts = contracts.filter((contract) => !activeEmploymentId || contract.employment_id === activeEmploymentId);

  return { activeEmploymentId, employees, employments, selectedContracts };
}
