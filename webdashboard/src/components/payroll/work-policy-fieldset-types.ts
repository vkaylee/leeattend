import type { WorkPolicyVersionFields } from "@/lib/api/payroll";

export interface ReferenceOptions {
  overtimeVersions: { id: string; label: string }[];
  patterns: { id: string; label: string }[];
  salaryComponents: { id: string; label: string }[];
}

export interface WorkPolicyFieldsetProps {
  form: WorkPolicyVersionFields;
  readOnly: boolean;
  updateField: <K extends keyof WorkPolicyVersionFields>(key: K, value: WorkPolicyVersionFields[K]) => void;
}
