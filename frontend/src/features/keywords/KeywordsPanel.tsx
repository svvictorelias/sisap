import { useState, type FormEvent } from "react";
import { useAddKeyword, useDeleteKeyword, useKeywords } from "./useKeywords";
import { ApiError } from "@/lib/api/client";

export function KeywordsPanel() {
  const { data, isLoading, isError, error, refetch } = useKeywords();
  const addMutation = useAddKeyword();
  const deleteMutation = useDeleteKeyword();
  const [value, setValue] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setFormError(null);
    const trimmed = value.trim();
    if (trimmed.length === 0) {
      setFormError("Keyword cannot be empty.");
      return;
    }
    try {
      await addMutation.mutateAsync(trimmed);
      setValue("");
    } catch (err) {
      if (err instanceof ApiError) {
        setFormError(err.message);
      } else {
        setFormError("Failed to add keyword.");
      }
    }
  }

  return (
    <section aria-labelledby="keywords-heading" className="card p-5">
      <header className="flex items-center justify-between">
        <div>
          <h2 id="keywords-heading" className="text-lg font-semibold text-slate-900">
            Keywords
          </h2>
          <p className="text-sm text-slate-500">Monitored against CN and every DNS SAN.</p>
        </div>
        <span className="pill bg-brand-100 text-brand-700">
          {data ? data.length : 0} tracked
        </span>
      </header>

      <form
        onSubmit={handleSubmit}
        className="mt-4 flex flex-col gap-2 sm:flex-row sm:items-start"
        aria-describedby="keyword-form-error"
      >
        <div className="flex-1">
          <label htmlFor="keyword-input" className="sr-only">
            New keyword
          </label>
          <input
            id="keyword-input"
            className="input"
            placeholder="e.g. paypal, mybank, gov.br"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            maxLength={255}
            disabled={addMutation.isPending}
          />
        </div>
        <button
          type="submit"
          className="btn-primary whitespace-nowrap"
          disabled={addMutation.isPending || value.trim().length === 0}
        >
          {addMutation.isPending ? "Adding…" : "Add keyword"}
        </button>
      </form>
      {formError && (
        <p id="keyword-form-error" role="alert" className="mt-2 text-sm text-danger-600">
          {formError}
        </p>
      )}

      <div className="mt-5">
        {isLoading && <p className="text-sm text-slate-500">Loading keywords…</p>}
        {isError && (
          <div
            role="alert"
            className="rounded-md border border-danger-100 bg-danger-50 p-3 text-sm text-danger-700"
          >
            <p>Failed to load keywords{error instanceof Error ? `: ${error.message}` : ""}.</p>
            <button type="button" className="btn-ghost mt-2" onClick={() => void refetch()}>
              Try again
            </button>
          </div>
        )}
        {!isLoading && !isError && (data?.length ?? 0) === 0 && (
          <p className="text-sm text-slate-500">No keywords yet — add one to start monitoring.</p>
        )}
        {!isLoading && (data?.length ?? 0) > 0 && (
          <ul className="flex flex-wrap gap-2" aria-label="Monitored keywords">
            {data!.map((kw) => (
              <li key={kw.id}>
                <span className="inline-flex items-center gap-1 rounded-full border border-slate-200 bg-slate-50 py-1 pl-3 pr-1 text-sm text-slate-700">
                  {kw.value}
                  <button
                    type="button"
                    onClick={() => deleteMutation.mutate(kw.id)}
                    className="rounded-full p-1 text-slate-400 hover:bg-danger-100 hover:text-danger-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500"
                    aria-label={`Remove keyword ${kw.value}`}
                    disabled={deleteMutation.isPending}
                  >
                    <svg
                      width="14"
                      height="14"
                      viewBox="0 0 20 20"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      strokeLinecap="round"
                      aria-hidden="true"
                    >
                      <path d="M5 5l10 10M15 5L5 15" />
                    </svg>
                  </button>
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  );
}
