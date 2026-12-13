import { fireEvent, render, screen } from "@testing-library/react";

import { describe, expect, it, vi } from "vitest";

import { PayrollHeader } from "../payroll-header";

vi.mock("react-i18next", () => ({
  useTranslation: () => ({ t: (key: string, fallback?: string) => typeof fallback === "string" ? fallback : key }),
}));

describe("PayrollHeader", () => {
  const props = {
    calcMonth: 5,
    calcYear: 2026,
    onChangeMonth: vi.fn(),
    onMonthYearChange: vi.fn(),
    onOpenBatchCalc: vi.fn(),
    selectedCount: 1,
  };

  it("shows locked lifecycle badge without disabling actions when isLocked is false", () => {
    render(<PayrollHeader {...props} isLocked={false} lifecycleStatus="LOCKED" onToggleLock={vi.fn()} />);
    expect(screen.getByText("payroll.lifecycle.locked_badge")).toBeInTheDocument();
    expect(screen.getByTestId("calculate-batch-btn")).toBeEnabled();
    expect(screen.getByRole("button", { name: "payroll.lifecycle.lock_btn" })).toBeInTheDocument();
  });

  it("confirms unlock before invoking the action and disables calculation when locked", () => {
    const onToggleLock = vi.fn();
    render(<PayrollHeader {...props} isLocked onToggleLock={onToggleLock} />);
    expect(screen.getByTestId("calculate-batch-btn")).toBeDisabled();
    fireEvent.click(screen.getByRole("button", { name: "payroll.lifecycle.unlock_btn" }));
    expect(onToggleLock).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "payroll.lifecycle.unlock_btn" }));
    expect(onToggleLock).toHaveBeenCalledOnce();
  });
});
