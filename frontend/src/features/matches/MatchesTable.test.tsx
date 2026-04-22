import { describe, expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { MatchesTable } from "./MatchesTable";
import { renderWithProviders } from "@/test/renderWithProviders";
import { server } from "@/test/server";
import type { MatchesPage } from "@/lib/api/types";

const BASE = "http://localhost:8080/api/v1";

describe("MatchesTable", () => {
  it("shows an empty state when no matches", async () => {
    renderWithProviders(<MatchesTable />);
    await waitFor(() => expect(screen.getByText(/no matches yet/i)).toBeInTheDocument());
  });

  it("renders highlighted match rows", async () => {
    const page: MatchesPage = {
      total: 1,
      items: [
        {
          id: 1,
          logIndex: 42,
          domain: "paypal-login.phish.example",
          issuer: "CN=Example CA, O=Example",
          matchedKeyword: "paypal",
          notBefore: new Date("2026-01-01").toISOString(),
          notAfter: new Date("2027-01-01").toISOString(),
          observedAt: new Date().toISOString(),
        },
      ],
    };
    server.use(http.get(`${BASE}/matches`, () => HttpResponse.json(page)));

    renderWithProviders(<MatchesTable />);
    const row = await screen.findByTestId("match-row");
    expect(row).toHaveTextContent("paypal-login.phish.example");
    expect(row).toHaveTextContent("paypal");
    expect(row).toHaveTextContent("Example CA");
  });

  it("renders an error state on API failure", async () => {
    server.use(http.get(`${BASE}/matches`, () => new HttpResponse(null, { status: 500 })));
    renderWithProviders(<MatchesTable />);
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent(/failed to load/i));
  });
});
