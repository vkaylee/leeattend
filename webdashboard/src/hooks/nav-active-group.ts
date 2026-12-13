import { ROUTES } from "@/lib/routes";

import type { NavGroup } from "./use-nav-menu-items";

const ORG_PATHS: string[] = [
  ROUTES.EMPLOYEES, ROUTES.DEPARTMENTS,
  ROUTES.ORG_CHART, ROUTES.CONTRACTS, ROUTES.ECONTRACTS, ROUTES.ASSIGNMENTS,
  ROUTES.WORKING_CONDITIONS, ROUTES.LIFECYCLE, ROUTES.EMPLOYMENT_PHASES,
  ROUTES.ATTENDANCE_POLICY_ASSIGNMENTS,
];
const TIME_PATHS: string[] = [
  ROUTES.ATTENDANCE_LOGS, ROUTES.LEAVE_REQUESTS, ROUTES.ATTENDANCE_ADJUSTMENTS,
  ROUTES.REPORTS, ROUTES.LEAVE_BALANCES, ROUTES.SHIFT_SWAPS, ROUTES.APPROVALS, ROUTES.APPROVALS_OT,
  ROUTES.HOLIDAYS,
];
const SHIFTS_PATHS: string[] = [ROUTES.SHIFTS];
const PAYROLL_PATHS: string[] = [ROUTES.PAYROLL, ROUTES.SALARY_MANAGEMENT, ROUTES.DOCUMENTS];

function matchesPathOrChild(pathname: string, path: string): boolean {
  return pathname === path || pathname.startsWith(`${path}/`);
}

const ACTIVE_NAV_GROUP_MATCHERS: readonly {
  group: NavGroup;
  matches: (pathname: string) => boolean;
}[] = [
  { group: "dashboard", matches: (pathname) => pathname === ROUTES.HOME || pathname === ROUTES.DASHBOARD },
  { group: "org", matches: (pathname) => ORG_PATHS.some((path) => matchesPathOrChild(pathname, path)) },
  { group: "time", matches: (pathname) => TIME_PATHS.some((path) => matchesPathOrChild(pathname, path)) },
  { group: "shifts", matches: (pathname) => SHIFTS_PATHS.some((path) => matchesPathOrChild(pathname, path)) },
  { group: "payroll", matches: (pathname) => PAYROLL_PATHS.some((path) => matchesPathOrChild(pathname, path)) },
  { group: "settings", matches: (pathname) => pathname.startsWith(ROUTES.SETTINGS.ROOT) },
  {
    group: "system",
    matches: (pathname) => pathname === ROUTES.AUDIT_LOGS || pathname.startsWith("/system/") || pathname.startsWith("/infra/"),
  },
  { group: "ess", matches: (pathname) => pathname.startsWith("/ess/") },
];

/** Determine the active navigation group from the current route. */
export function getActiveNavGroup(pathname: string): NavGroup | null {
  return ACTIVE_NAV_GROUP_MATCHERS.find(({ matches }) => matches(pathname))?.group ?? null;
}
