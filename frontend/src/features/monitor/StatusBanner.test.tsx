import { describe, expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { StatusBanner } from "./StatusBanner";
import { renderWithProviders } from "@/test/renderWithProviders";
import { server } from "@/test/server";

const BASE = "http://localhost:8080/api/v1";

describe("StatusBanner", () => {
  it("renders active state with metrics", async () => {
    renderWithProviders(<StatusBanner />);
    await waitFor(() => expect(screen.getByTestId("status-banner")).toBeInTheDocument());
    expect(screen.getByRole("heading", { name: /monitor active/i })).toBeInTheDocument();
    expect(screen.getByText("Processed")).toBeInTheDocument();
  });

  it("shows an error banner if the API fails", async () => {
    server.use(http.get(`${BASE}/status`, () => new HttpResponse(null, { status: 500 })));
    renderWithProviders(<StatusBanner />);
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent(/status unavailable/i));
  });
});
