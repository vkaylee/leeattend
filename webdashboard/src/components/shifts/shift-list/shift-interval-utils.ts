import type { Shift } from "@/lib/api";

export function getFirstShiftInterval(shift: { intervals?: Shift["intervals"] | null }) {
  return shift.intervals?.at(0);
}

/** Extract interval fields from the first interval of a shift. */
// eslint-disable-next-line complexity -- intentionally co-located null-safe accessors; each ?? branch is trivial
export function parseShiftInterval(shift: Shift) {
  const iv = getFirstShiftInterval(shift);
  return {
    startTime: iv?.start_time ?? null,
    endTime: iv?.end_time ?? null,
    breakStart: iv?.break_start ?? null,
    breakEnd: iv?.break_end ?? null,
    breakDuration: iv?.break_duration_minutes ?? 0,
  };
}
