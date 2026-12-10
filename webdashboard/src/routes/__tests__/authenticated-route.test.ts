import { QueryClient } from "@tanstack/react-query";

import { beforeEach, describe, expect, it, vi } from "vitest";

const { redirect, clearAuthSession } = vi.hoisted(() => ({
  redirect: vi.fn((options: { to: string }) => ({ ...options, isRedirect: true })),
  clearAuthSession: vi.fn(),
}));

vi.mock("@tanstack/react-router", () => ({
  createFileRoute: () => (options: unknown) => ({ options }),
  redirect,
  Outlet: () => null,
}));

vi.mock("@/components/ui/typography", () => ({
  Typography: () => null,
}));

vi.mock("@/hooks/use-profile", () => ({
  profileKeys: { me: ["profile-me"] },
}));

vi.mock("@/lib/api", () => ({
  fetchMe: vi.fn(),
  clearAuthSession,
}));

import { fetchMe } from "@/lib/api";

import { Route } from "../_authenticated";

type BeforeLoad = NonNullable<typeof Route.options.beforeLoad>;

function guardContext(queryClient: QueryClient): Parameters<BeforeLoad>[0] {
  return {
    context: { queryClient },
    abortController: new AbortController(),
    preload: false,
    params: {},
    search: {},
    location: {
      href: "/", pathname: "/", search: {}, searchStr: "", hash: "",
      state: { __TSR_index: 0 }, publicHref: "/", external: false,
    },
    navigate: vi.fn(),
    buildLocation: vi.fn(),
    cause: "enter",
    matches: [],
    routeId: "/_authenticated",
  };
}

function getBeforeLoad(): BeforeLoad {
  const beforeLoad = Route.options.beforeLoad;
  if (!beforeLoad) throw new Error("Missing authenticated route guard");
  return beforeLoad;
}

describe("authenticated route guard behavior", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("keeps an authenticated user after profile bootstrap", async () => {
    const user = { id: "user-1", email: "user@example.test" };
    const queryClient = new QueryClient();
    queryClient.setQueryData(["profile-me"], user);

    await expect(getBeforeLoad()(guardContext(queryClient))).resolves.toEqual({ user });
    expect(clearAuthSession).not.toHaveBeenCalled();
    expect(redirect).not.toHaveBeenCalled();
  });

  it("redirects when profile bootstrap returns no user", async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData(["profile-me"], null);

    await expect(getBeforeLoad()(guardContext(queryClient))).rejects.toMatchObject({ to: "/login", isRedirect: true });
    expect(clearAuthSession).toHaveBeenCalled();
    expect(redirect).toHaveBeenCalledWith({ to: "/login" });
  });

  it("does not clear the session twice after API auth expiry", async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    vi.mocked(fetchMe).mockRejectedValueOnce(new Error("Session expired"));

    await expect(getBeforeLoad()(guardContext(queryClient))).rejects.toMatchObject({ to: "/login", isRedirect: true });
    expect(clearAuthSession).not.toHaveBeenCalled();
    expect(redirect).toHaveBeenCalledWith({ to: "/login" });
  });
});
