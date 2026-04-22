import { useState } from "react";
import { useMatches } from "./useMatches";
import type { Match } from "@/lib/api/types";

function formatDate(value: string): string {
  if (!value) return "—";
  const d = new Date(value);
  if (Number.isNaN(d.getTime()) || d.getTime() <= 0) return "—";
  return d.toLocaleString();
}

function shortIssuer(issuer: string): string {
  const match = issuer.match(/CN=([^,]+)/);
  return match ? match[1] : issuer;
}

export function MatchesTable() {
  const [query, setQuery] = useState("");
  const { data, isLoading, isError, error, refetch } = useMatches({ limit: 100, q: query });

  return (
    <section aria-labelledby="matches-heading" className="card p-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 id="matches-heading" className="text-lg font-semibold text-slate-900">
            Matched certificates
          </h2>
          <p className="text-sm text-slate-500">
            Highlighted rows contain a monitored keyword in CN or a SAN.
          </p>
        </div>
        <label htmlFor="matches-search" className="sr-only">
          Search matches
        </label>
        <input
          id="matches-search"
          type="search"
          className="input max-w-xs"
          placeholder="Filter by domain / keyword…"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
      </header>

      <div className="mt-4 overflow-x-auto">
        {isLoading && <p className="p-4 text-sm text-slate-500">Loading matches…</p>}
        {isError && (
          <div
            role="alert"
            className="rounded-md border border-danger-100 bg-danger-50 p-3 text-sm text-danger-700"
          >
            <p>Failed to load matches{error instanceof Error ? `: ${error.message}` : ""}.</p>
            <button type="button" className="btn-ghost mt-2" onClick={() => void refetch()}>
              Try again
            </button>
          </div>
        )}
        {!isLoading && !isError && (data?.items.length ?? 0) === 0 && (
          <p className="p-4 text-sm text-slate-500">
            No matches yet. They will appear here as soon as the poller finds a CN/SAN containing a
            configured keyword.
          </p>
        )}
        {!isLoading && (data?.items.length ?? 0) > 0 && (
          <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
            <thead>
              <tr className="text-xs uppercase tracking-wide text-slate-500">
                <th scope="col" className="whitespace-nowrap px-3 py-2">
                  Domain
                </th>
                <th scope="col" className="whitespace-nowrap px-3 py-2">
                  Keyword
                </th>
                <th scope="col" className="whitespace-nowrap px-3 py-2">
                  Issuer
                </th>
                <th scope="col" className="whitespace-nowrap px-3 py-2">
                  Not before
                </th>
                <th scope="col" className="whitespace-nowrap px-3 py-2">
                  Not after
                </th>
                <th scope="col" className="whitespace-nowrap px-3 py-2">
                  Observed
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {data!.items.map((m) => (
                <Row key={m.id} match={m} />
              ))}
            </tbody>
          </table>
        )}
      </div>
      {data && data.total > data.items.length && (
        <p className="mt-3 text-xs text-slate-500">
          Showing {data.items.length} of {data.total} matches — refine the filter to narrow down.
        </p>
      )}
    </section>
  );
}

function Row({ match }: { match: Match }) {
  return (
    <tr className="bg-danger-50/60 hover:bg-danger-50" data-testid="match-row">
      <td className="px-3 py-2 font-medium text-danger-700">
        <span className="inline-flex items-center gap-2">
          <span
            aria-hidden="true"
            className="inline-block h-2 w-2 rounded-full bg-danger-500"
          />
          {match.domain}
        </span>
      </td>
      <td className="px-3 py-2">
        <span className="pill bg-danger-100 text-danger-700">{match.matchedKeyword}</span>
      </td>
      <td className="px-3 py-2 text-slate-700">{shortIssuer(match.issuer)}</td>
      <td className="px-3 py-2 whitespace-nowrap text-slate-600">{formatDate(match.notBefore)}</td>
      <td className="px-3 py-2 whitespace-nowrap text-slate-600">{formatDate(match.notAfter)}</td>
      <td className="px-3 py-2 whitespace-nowrap text-slate-600">{formatDate(match.observedAt)}</td>
    </tr>
  );
}
