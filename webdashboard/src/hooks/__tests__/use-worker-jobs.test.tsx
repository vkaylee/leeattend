import type { ReactNode } from "react";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";

import { describe, expect, it, vi } from "vitest";

import { fetchMonitorJobs } from "@/lib/api/attendance";

import { useWorkerJobs } from "../use-worker-monitor";

vi.mock("@/lib/api/attendance", () => ({ fetchMonitorJobs: vi.fn() }));

describe("useWorkerJobs legacy responses", () => {
  it.each([undefined, null])("paginates legacy jobs when durable section is %s", async (durableJobs) => {
    vi.mocked(fetchMonitorJobs).mockReset();
    vi.mocked(fetchMonitorJobs)
      .mockResolvedValueOnce({ jobs: [], next_cursor: 12, durable_jobs: durableJobs })
      .mockResolvedValueOnce({ jobs: [], next_cursor: null, durable_jobs: durableJobs });
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    const { result } = renderHook(() => useWorkerJobs({ limit: 20 }), { wrapper });
    await waitFor(() => { expect(result.current.hasNextPage).toBe(true); });
    await act(async () => { await result.current.fetchNextPage(); });
    expect(fetchMonitorJobs).toHaveBeenLastCalledWith(expect.objectContaining({
      cursor: 12,
      durable_cursor: null,
      include_durable: false,
      include_legacy: true,
    }));
    await waitFor(() => { expect(result.current.hasNextPage).toBe(false); });
  });
});
