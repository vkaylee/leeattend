import type { TFunction } from "i18next";

export interface IntervalPreviewData {
  breakDuration: number;
  breakEnd: string;
  breakPunchMode?: "none" | "required";
  breakStart: string;
  endDayOffset?: number;
  endTime: string;
  intervalName: string;
  isFixedBreak: boolean;
  startDayOffset?: number;
  startTime: string;
}

export interface ShiftTimelinePreviewProps {
  intervals: IntervalPreviewData[];
}

export interface TimelineBarProps {
  breakEnd: string;
  breakStart: string;
  endMin: number;
  isCrossMidnight: boolean;
  isFixedBreak: boolean;
  shiftEnd: string;
  shiftStart: string;
  startMin: number;
}

export interface ShiftDetailsListProps {
  intervals: IntervalPreviewData[];
  t: TFunction;
}
