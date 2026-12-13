import { useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";

import { createQueryKey } from "@/lib/query-keys";

export function useInvalidateStaging() {
  const queryClient = useQueryClient();
  return useCallback(async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: createQueryKey("staging-logs") }),
      queryClient.invalidateQueries({ queryKey: createQueryKey("staging-logs-count") }),
      queryClient.invalidateQueries({ queryKey: createQueryKey("attendance-raw-logs") }),
    ]);
  }, [queryClient]);
}
