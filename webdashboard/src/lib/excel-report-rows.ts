export interface SummaryRow {
  employee_name: string;
  total_leave_days: number;
  total_ot_units: number;
  total_std_units: number;
}

export interface DetailRow {
  actual_in: string | null;
  actual_out: string | null;
  date: string;
  employee_name: string;
  ot_claim_status?: string | null;
  ot_work_units: number;
  scheduled_end: string | null;
  scheduled_start: string | null;
  status: string;
  std_work_units: number;
}

export type AttendanceRow = SummaryRow | DetailRow;

export function isSummaryRow(row: AttendanceRow): row is SummaryRow {
  return "total_std_units" in row;
}

export function isDetailRow(row: AttendanceRow): row is DetailRow {
  return "date" in row && "status" in row;
}
