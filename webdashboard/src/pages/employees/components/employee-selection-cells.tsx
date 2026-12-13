import { Building2 } from "lucide-react";

import type { Employee } from "@/lib/api/types";

export function DepartmentCell({ employee }: { employee: Employee }) {
  return employee.department_name ? (
    <span className="inline-flex items-center gap-1.5 px-3 py-1 bg-blue-50 dark:bg-blue-950 text-blue-600 dark:text-blue-300 rounded-xl text-[10px] font-bold uppercase tracking-widest border border-blue-100 dark:border-blue-800">
      <Building2 className="opacity-60" size={12} />{employee.department_name}
    </span>
  ) : <span className="text-slate-300 dark:text-slate-600">—</span>;
}

export function HireDateCell({ date, formatDate }: { date?: string | null; formatDate?: (date: string) => string }) {
  return date ? (
    <span className="font-mono text-xs text-slate-600 dark:text-slate-300">{formatDate ? formatDate(date) : date}</span>
  ) : <span className="text-slate-300 dark:text-slate-600">—</span>;
}

export function SelectionHeader({ checked, onChange, label }: { checked?: boolean; onChange?: () => void; label: string }) {
  return (
    <div className="flex items-center pl-4 w-10">
      <input
        aria-label={label}
        checked={checked}
        className="size-4 rounded border-slate-300 dark:border-slate-700 text-primary-600 focus:ring-primary-500 cursor-pointer"
        data-testid="select-all-employees"
        onChange={onChange}
        type="checkbox"
      />
    </div>
  );
}

export function SelectionCell({ employee, onToggle, selectedRowIds }: { employee: Employee; onToggle: (id: string) => void; selectedRowIds?: string[] }) {
  return (
    <div className="flex items-center pl-4">
      <input
        aria-label={`Select ${employee.full_name}`}
        checked={selectedRowIds?.includes(employee.id)}
        className="size-4 rounded border-slate-300 dark:border-slate-700 text-primary-600 focus:ring-primary-500 cursor-pointer"
        data-testid={`select-employee-${employee.id}`}
        onChange={() => { onToggle(employee.id); }}
        type="checkbox"
      />
    </div>
  );
}
