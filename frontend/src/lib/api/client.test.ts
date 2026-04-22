import { describe, expect, it } from "vitest";
import { http, HttpResponse } from "msw";
import { api, ApiError } from "./client";
import { server } from "@/test/server";

const BASE = "http://localhost:8080/api/v1";

describe("api client", () => {
  it("decodes JSON error envelopes as ApiError", async () => {
    server.use(
      http.post(`${BASE}/keywords`, () =>
        HttpResponse.json(
          { error: { code: "duplicate", message: "already there" } },
          { status: 409 },
        ),
      ),
    );

    await expect(api.addKeyword("dup")).rejects.toBeInstanceOf(ApiError);

    try {
      await api.addKeyword("dup");
      throw new Error("should have thrown");
    } catch (err) {
      expect(err).toBeInstanceOf(ApiError);
      const apiErr = err as ApiError;
      expect(apiErr.status).toBe(409);
      expect(apiErr.code).toBe("duplicate");
      expect(apiErr.message).toBe("already there");
    }
  });

  it("returns undefined on 204", async () => {
    server.use(http.delete(`${BASE}/keywords/:id`, () => new HttpResponse(null, { status: 204 })));
    await expect(api.deleteKeyword(1)).resolves.toBeUndefined();
  });
});
