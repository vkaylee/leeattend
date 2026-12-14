import { describe, expect, it } from "vitest";

import { getEmploymentPhaseSearchValues } from "../use-employment-phase-employee-data";

describe("getEmploymentPhaseSearchValues", () => {
  it("uses the existing defaults for missing values", () => {
    expect(getEmploymentPhaseSearchValues({})).toEqual({
      selectedEmployeeId: "",
      page: 1,
      limit: 50,
      status: "",
    });
  });

  it("preserves supplied falsy values rather than replacing them", () => {
    expect(getEmploymentPhaseSearchValues({ employeeId: "", page: 0, limit: 0, status: "" })).toEqual({
      selectedEmployeeId: "",
      page: 0,
      limit: 0,
      status: "",
    });
  });

  it("preserves selected search values", () => {
    expect(getEmploymentPhaseSearchValues({ employeeId: "employee", page: 2, limit: 25, status: "active" })).toEqual({
      selectedEmployeeId: "employee",
      page: 2,
      limit: 25,
      status: "active",
    });
  });
});
