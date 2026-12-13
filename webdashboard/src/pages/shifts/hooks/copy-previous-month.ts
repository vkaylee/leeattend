import type { QueryClient } from "@tanstack/react-query";
import type { TFunction } from "i18next";

import { format, subMonths, startOfMonth, endOfMonth } from "date-fns";

import type { useToast } from "@/components/ui/toast";

import { translateRosterEntriesToMonth } from "@/components/shifts/roster/roster-utils";
import { fetchSchedules, bulkUpsertRoster } from "@/lib/api";

import { runRosterBulk } from "./roster-bulk-utils";

interface CopyPreviousMonthOptions { currentMonth: Date;
monthDays: Date[];
queryClient: QueryClient;
t: TFunction;
toast: ReturnType<typeof useToast>;  }

export async function copyPreviousMonth({
  currentMonth,
  monthDays,
  queryClient,
  toast,
  t,
}: CopyPreviousMonthOptions): Promise<void> {
  const prevMonth = subMonths(currentMonth, 1);
  const prevStartStr = format(startOfMonth(prevMonth), "yyyy-MM-dd");
  const prevEndStr = format(endOfMonth(prevMonth), "yyyy-MM-dd");

  try {
    const prevSchedules = await fetchSchedules({ startDate: prevStartStr, endDate: prevEndStr });
    // ponytail: Bulk roster accepts one shift per day; support multi-shift payload before copying these days.
    const hasMultiShiftRoster = prevSchedules.some(({ schedules }) => {
      const workDates = new Set<string>();
      return schedules.some(({ date, source, shift_id }) => {
        if (source !== "roster" || !shift_id) return false;
        if (workDates.has(date)) return true;
        workDates.add(date);
        return false;
      });
    });
    if (hasMultiShiftRoster) {
      toast.error(t("shifts.messages.copy_multi_shift_unsupported"));
      return;
    }
    const currentYearMonth = format(currentMonth, "yyyy-MM");
    const monthDayStrings = new Set(
      monthDays.map((d) => format(d, "yyyy-MM-dd")),
    );

    const employeeEntries = translateRosterEntriesToMonth(
      prevSchedules,
      currentYearMonth,
      monthDayStrings,
    );

    if (employeeEntries.length === 0) {
      toast.warning(t("shifts.messages.no_previous_data"));
      return;
    }

    await runRosterBulk({
      items: employeeEntries,
      worker: async ({ employeeId, rosterEntries }) => {
        await bulkUpsertRoster(employeeId, rosterEntries);
      },
      queryClient,
      invalidateKeys: [["schedules"], ["assignment_history"]],
      toast,
      t,
      partialFailureKey: "shifts.messages.bulk_partial_failure",
      successKey: "shifts.messages.bulk_update_success",
    });
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : String(e));
  }
}
