import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api/client";
import type { MatchesPage } from "@/lib/api/types";

export function useMatches(params: { limit?: number; offset?: number; q?: string } = {}) {
  return useQuery<MatchesPage>({
    queryKey: ["matches", params],
    queryFn: () => api.listMatches(params),
    refetchInterval: 30_000,
  });
}
