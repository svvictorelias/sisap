import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api/client";
import type { Status } from "@/lib/api/types";

export function useStatus() {
  return useQuery<Status>({
    queryKey: ["status"],
    queryFn: () => api.status(),
    refetchInterval: 10_000,
    refetchIntervalInBackground: false,
  });
}
