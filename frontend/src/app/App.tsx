import { KeywordsPanel } from "@/features/keywords/KeywordsPanel";
import { StatusBanner } from "@/features/monitor/StatusBanner";
import { MatchesTable } from "@/features/matches/MatchesTable";
import { ExportButton } from "@/features/export/ExportButton";

export function App() {
  return (
    <div className="min-h-screen">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-4 sm:px-6">
          <div className="flex items-center gap-3">
            <div
              className="flex h-10 w-10 items-center justify-center rounded-lg bg-brand-600 text-white"
              aria-hidden="true"
            >
              <svg
                width="20"
                height="20"
                viewBox="0 0 20 20"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
              >
                <path d="M10 2 3 5v5c0 4 3 7 7 8 4-1 7-4 7-8V5l-7-3Z" />
                <path d="m7 10 2 2 4-4" />
              </svg>
            </div>
            <div>
              <h1 className="text-lg font-semibold text-slate-900">Brand Protection Monitor</h1>
              <p className="text-xs text-slate-500">CT log watcher · keyword matcher</p>
            </div>
          </div>
          <ExportButton />
        </div>
      </header>

      <main className="mx-auto max-w-6xl space-y-6 px-4 py-6 sm:px-6">
        <StatusBanner />
        <KeywordsPanel />
        <MatchesTable />
      </main>

      <footer className="mx-auto max-w-6xl px-4 py-8 text-center text-xs text-slate-400 sm:px-6">
        <p>Proof of concept — certificates are polled from a CT log and matched client-side.</p>
      </footer>
    </div>
  );
}
