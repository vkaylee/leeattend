import { render, screen } from "@testing-library/react";
import React from "react";

import { describe, expect, it, vi } from "vitest";

// ── Mocks ────────────────────────────────────────────────────────────────────
const mockSetActions = vi.fn();
const mockFetchMyPermissions = vi.fn();
const { routeOptions } = vi.hoisted(() => ({
  routeOptions: new Map<string, { component?: React.ComponentType; beforeLoad?: () => Promise<void> }>(),
}));

vi.mock("@tanstack/react-router", () => ({
  createFileRoute: (path: string) => (opts: { component?: React.ComponentType; beforeLoad?: () => Promise<void> }) => {
    routeOptions.set(path, opts);
    return opts;
  },
  Outlet: () => <div data-testid="outlet" />,
  redirect: (opts: Record<string, unknown>) => ({ isRedirect: true, ...opts }),
}));

vi.mock("@/lib/api", () => ({
  fetchMyPermissions: () => mockFetchMyPermissions(),
}));

vi.mock("@/components/shifts/shifts-section-nav", () => ({
  ShiftsSectionNav: () => <div data-testid="shifts-section-nav" />,
}));

vi.mock("@/hooks/use-header-actions", () => ({
  useHeaderActions: () => ({ setActions: mockSetActions }),
  HeaderActionsProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

// Dynamic import so mocks are hoisted before the module loads
await import("../shifts");
await import("../reports");
await import("../attendance-adjustments");
await import("../attendance-logs");

function getRouteOptions(path: string) {
  const options = routeOptions.get(`/_authenticated/_organization/${path}`);
  if (!options?.beforeLoad) throw new Error(`Missing guard for ${path}`);
  return { ...options, beforeLoad: options.beforeLoad };
}

describe("Shifts layout route", () => {
  const { component: Component, beforeLoad } = getRouteOptions("shifts");
  if (!Component) throw new Error("Missing shifts component");

  it("injects ShiftsSectionNav into header actions on mount", () => {
    render(<Component />);

    expect(mockSetActions).toHaveBeenCalledTimes(1);

    const [[navElement]] = mockSetActions.mock.calls;
    const { container } = render(navElement);
    expect(container.querySelector('[data-testid="shifts-section-nav"]')).toBeInTheDocument();
  });

  it("renders Outlet (page content) below the section nav", () => {
    render(<Component />);

    expect(screen.getByTestId("outlet")).toBeInTheDocument();
  });

  it("cleans up header actions on unmount", () => {
    mockSetActions.mockClear();

    const { unmount } = render(<Component />);
    unmount();

    expect(mockSetActions).toHaveBeenCalledWith(null);
  });

  it("redirects employee without shift/roster permissions from /shifts", async () => {
    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["ess:clock", "schedules:read"] });
    await expect(beforeLoad()).rejects.toMatchObject({ isRedirect: true, to: "/" });

    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["shifts:read"] });
    await expect(beforeLoad()).resolves.toBeUndefined();
  });

  it("guards /reports, /attendance-adjustments, and /attendance-logs by permission", async () => {
    const reportsGuard = getRouteOptions("reports").beforeLoad;
    const adjustmentsGuard = getRouteOptions("attendance-adjustments").beforeLoad;
    const logsGuard = getRouteOptions("attendance-logs").beforeLoad;

    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["departments:read"] });
    await expect(reportsGuard()).rejects.toMatchObject({ isRedirect: true, to: "/" });
    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["reports:read"] });
    await expect(reportsGuard()).resolves.toBeUndefined();

    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["departments:read"] });
    await expect(adjustmentsGuard()).rejects.toMatchObject({ isRedirect: true, to: "/" });
    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["attendance:adjustments:approve"] });
    await expect(adjustmentsGuard()).resolves.toBeUndefined();

    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["departments:read"] });
    await expect(logsGuard()).rejects.toMatchObject({ isRedirect: true, to: "/" });
    mockFetchMyPermissions.mockResolvedValueOnce({ permissions: ["attendance:logs:read"] });
    await expect(logsGuard()).resolves.toBeUndefined();
  });
});
