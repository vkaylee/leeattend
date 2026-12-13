import { render, screen } from "@testing-library/react";

import { describe, expect, it } from "vitest";

import type { EmployeeTenureRecord } from "@/lib/api";

import { TenureHistorySection } from "../profile-sections";

const tenure: EmployeeTenureRecord = {
  id: "tenure-1",
  employee_id: "employee-1",
  employee_number: "EMP-1",
  hire_type: "new",
  prior_service_credit_days: 0,
  status: "active",
  start_date: "2026-01-01",
  rehire_eligible: true,
  relationships: null,
  created_at: "2026-01-01",
  updated_at: "2026-01-01",
};

const props = { formatDate: (date: string) => date, t: (key: string) => key };

describe("TenureHistorySection", () => {
  it("renders a tenure when relationships are null", () => {
    render(<TenureHistorySection {...props} tenures={[tenure]} />);
    expect(screen.getByText("EMP-1")).toBeInTheDocument();
  });

  it("renders relationship employer and dates", () => {
    render(<TenureHistorySection {...props} tenures={[{
      ...tenure,
      relationships: [{ id: "relationship-1", employer_id: "employer-1", employer_name: "Example employer", status: "active", start_date: "2026-01-01" }],
    }]} />);
    expect(screen.getByText("Example employer · 2026-01-01")).toBeInTheDocument();
  });

  it("renders the empty state without tenures", () => {
    render(<TenureHistorySection {...props} tenures={[]} />);
    expect(screen.getByText("employees.tenures.empty")).toBeInTheDocument();
  });
});
