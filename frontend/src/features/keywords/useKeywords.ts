import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, ApiError } from "@/lib/api/client";
import type { Keyword } from "@/lib/api/types";

const KEY = ["keywords"] as const;

export function useKeywords() {
  return useQuery<Keyword[]>({
    queryKey: KEY,
    queryFn: () => api.listKeywords(),
  });
}

export function useAddKeyword() {
  const qc = useQueryClient();
  return useMutation<Keyword, ApiError, string>({
    mutationFn: (value: string) => api.addKeyword(value),
    onSuccess: (created) => {
      qc.setQueryData<Keyword[]>(KEY, (prev) => (prev ? [created, ...prev] : [created]));
      void qc.invalidateQueries({ queryKey: ["status"] });
    },
  });
}

type DeleteContext = { previous?: Keyword[] };

export function useDeleteKeyword() {
  const qc = useQueryClient();
  return useMutation<void, ApiError, number, DeleteContext>({
    mutationFn: (id: number) => api.deleteKeyword(id),
    onMutate: async (id) => {
      await qc.cancelQueries({ queryKey: KEY });
      const previous = qc.getQueryData<Keyword[]>(KEY);
      qc.setQueryData<Keyword[]>(KEY, (prev) => prev?.filter((k) => k.id !== id) ?? []);
      return { previous };
    },
    onError: (_err, _id, ctx) => {
      if (ctx?.previous) qc.setQueryData(KEY, ctx.previous);
    },
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: KEY });
      void qc.invalidateQueries({ queryKey: ["status"] });
    },
  });
}
