import type { ApiErrorBody, Keyword, MatchesPage, Status } from "./types";

const DEFAULT_BASE_URL = "http://localhost:8080/api/v1";

export function apiBaseUrl(): string {
  const fromEnv = import.meta.env.VITE_API_URL;
  return typeof fromEnv === "string" && fromEnv.length > 0 ? fromEnv : DEFAULT_BASE_URL;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const url = apiBaseUrl().replace(/\/$/, "") + path;
  const res = await fetch(url, {
    ...init,
    headers: {
      Accept: "application/json",
      ...(init.body !== undefined ? { "Content-Type": "application/json" } : {}),
      ...init.headers,
    },
  });

  if (res.status === 204) {
    return undefined as T;
  }

  const contentType = res.headers.get("Content-Type") ?? "";
  const isJson = contentType.includes("application/json");

  if (!res.ok) {
    let code = "http_error";
    let message = `request failed with ${res.status}`;
    if (isJson) {
      try {
        const body = (await res.json()) as ApiErrorBody;
        if (body.error?.code) code = body.error.code;
        if (body.error?.message) message = body.error.message;
      } catch {
        /* ignore parse error */
      }
    }
    throw new ApiError(res.status, code, message);
  }

  if (!isJson) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

export const api = {
  listKeywords(): Promise<Keyword[]> {
    return request<Keyword[]>("/keywords");
  },
  addKeyword(value: string): Promise<Keyword> {
    return request<Keyword>("/keywords", {
      method: "POST",
      body: JSON.stringify({ value }),
    });
  },
  deleteKeyword(id: number): Promise<void> {
    return request<void>(`/keywords/${id}`, { method: "DELETE" });
  },
  listMatches(params: { limit?: number; offset?: number; q?: string } = {}): Promise<MatchesPage> {
    const qs = new URLSearchParams();
    if (params.limit != null) qs.set("limit", String(params.limit));
    if (params.offset != null) qs.set("offset", String(params.offset));
    if (params.q) qs.set("q", params.q);
    const suffix = qs.toString() ? `?${qs.toString()}` : "";
    return request<MatchesPage>(`/matches${suffix}`);
  },
  status(): Promise<Status> {
    return request<Status>("/status");
  },
  exportCsvUrl(): string {
    return apiBaseUrl().replace(/\/$/, "") + "/export.csv";
  },
};
