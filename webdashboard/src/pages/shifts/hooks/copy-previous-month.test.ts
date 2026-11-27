import type { QueryClient } from "@tanstack/react-query";
import type { TFunction } from "i18next";

import { describe, expect, it, vi } from "vitest";

import type { useToast } from "@/components/ui/toast";

import { bulkUpsertRoster, fetchSchedules } from "@/lib/api";

import { copyPreviousMonth } from "./copy-previous-month";

vi.mock("@/lib/api", () => ({ fetchSchedules: vi.fn(), bulkUpsertRoster: vi.fn() }));

describe("copyPreviousMonth", () => {
  it("rejects multi-shift roster before any writes", async () => {
    vi.mocked(fetchSchedules).mockResolvedValue([{
      employee_id: "employee", employment_id: "employment", full_name: "Employee", employee_id_number: "1",
      schedules: [
        { date: "2026-11-01", source: "roster", shift_id: "first" },
        { date: "2026-11-01", source: "roster", shift_id: "second" },
      ],
    }] as Awaited<ReturnType<typeof fetchSchedules>>);
    const toast = { error: vi.fn(), warning: vi.fn() };
    await copyPreviousMonth({
      currentMonth: new Date(2026, 11, 1), monthDays: [new Date(2026, 11, 1)],
      queryClient: {} as QueryClient, t: ((key: string) => key) as TFunction,
      toast: toast as unknown as ReturnType<typeof useToast>,
    });
    expect(toast.error).toHaveBeenCalledWith("shifts.messages.copy_multi_shift_unsupported");
    expect(bulkUpsertRoster).not.toHaveBeenCalled();
  });
});
