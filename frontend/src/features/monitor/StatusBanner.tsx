import { useStatus } from "./useStatus";

function formatTimestamp(value?: string): string {
  if (!value) return "never";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

export function StatusBanner() {
  const { data, isLoading, isError, error } = useStatus();

  if (isLoading) {
    return (
      <div className="card flex items-center gap-3 p-4" role="status" aria-live="polite">
        <span className="h-3 w-3 animate-pulse rounded-full bg-slate-300" aria-hidden="true" />
        <p className="text-sm text-slate-500">Loading monitor status…</p>
      </div>
    );
  }

  if (isError || !data) {
    return (
      <div
        role="alert"
        className="card flex items-center gap-3 border-danger-100 bg-danger-50 p-4 text-danger-700"
      >
        <span className="h-3 w-3 rounded-full bg-danger-500" aria-hidden="true" />
        <div>
          <p className="text-sm font-medium">Status unavailable</p>
          <p className="text-xs">{error instanceof Error ? error.message : "Unknown error"}</p>
        </div>
      </div>
    );
  }

  const active = data.active;
  const dotColor = active ? "bg-emerald-500" : "bg-slate-300";
  const dotPulse = active ? "animate-pulse" : "";

  return (
    <section
      className="card p-5"
      aria-labelledby="status-heading"
      data-testid="status-banner"
    >
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex items-center gap-3">
          <span
            className={`inline-flex h-3 w-3 rounded-full ${dotColor} ${dotPulse}`}
            aria-hidden="true"
          />
          <div>
            <h2 id="status-heading" className="text-lg font-semibold text-slate-900">
              Monitor {active ? "active" : "idle"}
            </h2>
            <p className="text-sm text-slate-500">
              Last cycle: {formatTimestamp(data.lastCycleAt)}
            </p>
          </div>
        </div>
        <dl className="grid grid-cols-2 gap-x-6 gap-y-1 text-sm sm:grid-cols-4">
          <Stat label="Processed" value={data.lastCycleProcessed} />
          <Stat label="Matched" value={data.lastCycleMatched} accent={data.lastCycleMatched > 0} />
          <Stat label="Keywords" value={data.keywordsCount} />
          <Stat label="Matches total" value={data.matchesCount} />
        </dl>
      </div>
      {data.lastError && (
        <p className="mt-3 rounded-md border border-warn-100 bg-warn-50 p-2 text-xs text-warn-700">
          Last error: {data.lastError}
        </p>
      )}
      {!data.lastError && !active && data.keywordsCount === 0 && (
        <p className="mt-3 text-xs text-slate-500">
          Add at least one keyword to start the monitoring cycle.
        </p>
      )}
    </section>
  );
}

function Stat({ label, value, accent }: { label: string; value: number; accent?: boolean }) {
  return (
    <div>
      <dt className="text-xs uppercase tracking-wide text-slate-500">{label}</dt>
      <dd
        className={`text-base font-semibold ${
          accent ? "text-danger-600" : "text-slate-900"
        }`}
      >
        {value}
      </dd>
    </div>
  );
}
