import { api } from "@/lib/api/client";

export function ExportButton() {
  return (
    <a
      className="btn-primary"
      href={api.exportCsvUrl()}
      download="matches.csv"
      rel="noopener"
      aria-label="Download matched certificates as CSV"
    >
      <svg
        width="16"
        height="16"
        viewBox="0 0 20 20"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
      >
        <path d="M10 3v10" />
        <path d="m5 9 5 5 5-5" />
        <path d="M3 17h14" />
      </svg>
      Export CSV
    </a>
  );
}
