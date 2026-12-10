import { render, screen, within } from "@testing-library/react";

import { describe, expect, it, vi } from "vitest";

import { AssignmentHistory } from "./assignment-history";

vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (key: string) => key }) }));
vi.mock("../../hooks/use-datetime", () => ({ useDateTimeFormatter: () => ({ formatDateTime: (value: string) => value }) }));

describe("AssignmentHistory", () => {
  it("labels explicit off separately from fixed shifts", () => {
    render(<AssignmentHistory history={[
      { id: "off", employee_id: "employee", employee_name: "Person", assignment_type: "explicit_off", shift_name: null, date_range: "2026-01-01", created_at: "2026-01-01" },
    ]} selectedEmployee={null} />);
    const row = screen.getByText("Person").closest("tr");
    expect(row).not.toBeNull();
    expect(within(row!).getAllByText("shifts.off_day")).toHaveLength(2);
    expect(within(row!).queryByText("shifts.types.fixed")).toBeNull();
  });
});
