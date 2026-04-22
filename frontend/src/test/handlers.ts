import { http, HttpResponse } from "msw";
import type { Keyword, MatchesPage, Status } from "@/lib/api/types";

const BASE = "http://localhost:8080/api/v1";

type KeywordStore = {
  keywords: Keyword[];
  nextId: number;
};

const store: KeywordStore = {
  keywords: [],
  nextId: 1,
};

export function resetStore() {
  store.keywords = [];
  store.nextId = 1;
}

export const handlers = [
  http.get(`${BASE}/keywords`, () => HttpResponse.json(store.keywords)),

  http.post(`${BASE}/keywords`, async ({ request }) => {
    const body = (await request.json()) as { value?: string };
    const value = (body.value ?? "").trim();
    if (!value) {
      return HttpResponse.json(
        { error: { code: "validation_error", message: "value is required" } },
        { status: 400 },
      );
    }
    if (store.keywords.some((k) => k.value.toLowerCase() === value.toLowerCase())) {
      return HttpResponse.json(
        { error: { code: "duplicate", message: "keyword already exists" } },
        { status: 409 },
      );
    }
    const kw: Keyword = {
      id: store.nextId++,
      value,
      createdAt: new Date().toISOString(),
    };
    store.keywords = [kw, ...store.keywords];
    return HttpResponse.json(kw, { status: 201 });
  }),

  http.delete(`${BASE}/keywords/:id`, ({ params }) => {
    const id = Number(params.id);
    const before = store.keywords.length;
    store.keywords = store.keywords.filter((k) => k.id !== id);
    if (store.keywords.length === before) {
      return HttpResponse.json(
        { error: { code: "not_found", message: "keyword not found" } },
        { status: 404 },
      );
    }
    return new HttpResponse(null, { status: 204 });
  }),

  http.get(`${BASE}/matches`, () => {
    const page: MatchesPage = { items: [], total: 0 };
    return HttpResponse.json(page);
  }),

  http.get(`${BASE}/status`, () => {
    const status: Status = {
      active: true,
      lastCycleProcessed: 100,
      lastCycleMatched: 2,
      keywordsCount: store.keywords.length,
      matchesCount: 2,
      lastCycleAt: new Date().toISOString(),
    };
    return HttpResponse.json(status);
  }),
];
