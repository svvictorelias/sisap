import { beforeEach, describe, expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { KeywordsPanel } from "./KeywordsPanel";
import { renderWithProviders } from "@/test/renderWithProviders";
import { resetStore } from "@/test/handlers";

describe("KeywordsPanel", () => {
  beforeEach(() => resetStore());

  it("shows an empty state and lets the user add a keyword", async () => {
    renderWithProviders(<KeywordsPanel />);

    expect(await screen.findByText(/no keywords yet/i)).toBeInTheDocument();

    const user = userEvent.setup();
    await user.type(screen.getByLabelText(/new keyword/i), "paypal");
    await user.click(screen.getByRole("button", { name: /add keyword/i }));

    expect(await screen.findByText("paypal")).toBeInTheDocument();
  });

  it("surfaces duplicate keyword errors from the API", async () => {
    renderWithProviders(<KeywordsPanel />);
    const user = userEvent.setup();

    await user.type(screen.getByLabelText(/new keyword/i), "mybank");
    await user.click(screen.getByRole("button", { name: /add keyword/i }));
    expect(await screen.findByText("mybank")).toBeInTheDocument();

    await user.type(screen.getByLabelText(/new keyword/i), "mybank");
    await user.click(screen.getByRole("button", { name: /add keyword/i }));

    await waitFor(() => {
      expect(screen.getByRole("alert")).toHaveTextContent(/already exists/i);
    });
  });

  it("deletes a keyword", async () => {
    renderWithProviders(<KeywordsPanel />);
    const user = userEvent.setup();

    await user.type(screen.getByLabelText(/new keyword/i), "gov.br");
    await user.click(screen.getByRole("button", { name: /add keyword/i }));
    await screen.findByText("gov.br");

    await user.click(screen.getByRole("button", { name: /remove keyword gov\.br/i }));
    await waitFor(() => expect(screen.queryByText("gov.br")).not.toBeInTheDocument());
  });
});
