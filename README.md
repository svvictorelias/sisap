# Brand Protection Monitor (PoC)

A Proof-of-Concept web application that monitors a public Certificate
Transparency (CT) log for certificates whose Common Name (CN) or any Subject
Alternative Name (SAN) contains a user-defined keyword — a signal of potential
brand phishing or domain abuse.

- **Backend** — Go service (CT log consumer + REST API)
- **Frontend** — React + TypeScript + Vite + Tailwind CSS
- **Database** — PostgreSQL
- **Orchestration** — Docker Compose

See [`CHALLENGE.md`](CHALLENGE.md) for the full specification and
[`AGENTS.md`](AGENTS.md) for repository-wide conventions.

---

## Dashboard

![Brand Protection Monitor dashboard showing an active poller, tracked keywords (gov, api, dev) and a table of matched certificates pulled from the Cloudflare Nimbus 2026 CT log](docs/screenshots/dashboard.png)

The screenshot above was captured against Cloudflare's `nimbus2026` RFC 6962 log.
Matched rows are highlighted and the keyword responsible for each hit is shown in
its own column (matches on CN **or** any SAN, case-insensitive).

---

## 1. Quick Start (Docker)

Prerequisites: Docker 24+ and Docker Compose v2.

```bash
cp .env.example .env              # tweak values if you want
docker compose up -d --build      # spin up db + migrations + backend + frontend
```

Open:

- Frontend dashboard: <http://localhost:8081>
- Backend health: <http://localhost:8080/healthz>
- Backend API root: <http://localhost:8080/api/v1>

Stop and clean up:

```bash
docker compose down           # stop containers
docker compose down -v        # also drop the Postgres volume
```

### Developer mode (hot reload)

`docker-compose.override.yml` enables hot-reload for both services:

```bash
docker compose up             # Vite on :5173, air on :8080
```

---

## 2. Running Without Docker

Prerequisites: Go 1.23+, Node 20+, `pnpm` (via Corepack), PostgreSQL 16.

### Database

```bash
createdb bpm
psql -d bpm -f backend/migrations/0001_init.up.sql
export DATABASE_URL="postgres://$USER@localhost:5432/bpm?sslmode=disable"
```

### Backend

```bash
cd backend
cp .env.example .env          # edit if needed
go run ./cmd/server
```

### Frontend

```bash
cd frontend
cp .env.example .env.local    # optional — defaults to http://localhost:8080/api/v1
pnpm install
pnpm dev                      # http://localhost:5173
```

---

## 3. Environment Variables

All configuration is loaded from env; no secrets are hardcoded. See
[`.env.example`](./.env.example) (root) and the per-service examples.

| Var                | Default                                          | Purpose                                     |
| ------------------ | ------------------------------------------------ | ------------------------------------------- |
| `APP_ENV`          | `development`                                    | Environment marker (logs only)              |
| `LOG_LEVEL`        | `info`                                           | `debug` / `info` / `warn` / `error`         |
| `HTTP_ADDR`        | `:8080`                                          | Backend HTTP listen address                 |
| `DATABASE_URL`     | _required_                                       | Postgres DSN                                |
| `CT_LOG_BASE_URL`  | `https://log.sycamore.ct.letsencrypt.org/2026h1/`| Monitored CT log root                       |
| `CT_POLL_INTERVAL` | `60s`                                            | How often to fetch a new batch              |
| `CT_BATCH_SIZE`    | `100`                                            | Entries fetched per cycle                   |
| `CT_HTTP_TIMEOUT`  | `15s`                                            | Per-request timeout for CT log calls        |
| `FRONTEND_ORIGIN`  | `http://localhost:5173,http://localhost:8081`    | Comma-separated CORS allowlist              |
| `VITE_API_URL`     | `http://localhost:8080/api/v1`                   | Base URL baked into the frontend build      |

---

## 4. Architecture

```
┌──────────────┐   REST/JSON   ┌──────────────────────────┐
│  React SPA   │ ───────────▶ │  Go backend              │
│  (Vite)      │              │  ┌──────────────────────┐│
└──────────────┘              │  │ HTTP (net/http mux)  ││
        ▲                     │  └──────────────────────┘│
        │ static (nginx)      │  ┌──────────────────────┐│
        │                     │  │ Monitor (poller)     ││ ─▶  CT log (RFC 6962)
        ▼                     │  └──────────────────────┘│
   http://:8081               │  ┌──────────────────────┐│
                              │  │ Matcher (CN + SANs)  ││
                              │  └──────────────────────┘│
                              │  ┌──────────────────────┐│
                              │  │ Storage (pgx + SQL)  ││ ─▶  PostgreSQL
                              │  └──────────────────────┘│
                              └──────────────────────────┘
```

### Data flow (one poller cycle)

Runtime sequence of a single polling tick — from the CT log all the way to the
rendered row in the dashboard.

```
                         ┌──────────────────────────┐
     CT log              │ Cloudflare Nimbus 2026   │  RFC 6962
  (HTTPS, JSON)          │  /ct/v1/get-sth          │
                         │  /ct/v1/get-entries      │
                         └────────────┬─────────────┘
                                      │ every CT_POLL_INTERVAL (60s)
                                      ▼
 ┌────────────────────────────────────────────────────────────────┐
 │                       backend (Go)                             │
 │                                                                │
 │  ┌──────────┐   tree_size   ┌──────────┐   CT_BATCH_SIZE (100) │
 │  │  Poller  │──────────────▶│ CT Client│──────────────┐        │
 │  └────┬─────┘               └──────────┘              │        │
 │       │                                               ▼        │
 │       │   leaf bytes → base64 decode → MerkleTreeLeaf          │
 │       │   → x509.Certificate → (CN, DNSNames, issuer, dates)   │
 │       │                                                        │
 │       ▼                                                        │
 │  ┌──────────┐   CN / SAN × keyword (case-insensitive substring)│
 │  │ Matcher  │──────────────────────────────────────────┐       │
 │  └──────────┘                                          │       │
 │                                                        ▼       │
 │                                  ┌──────────────────────────┐  │
 │                                  │ Repo (pgx)               │  │
 │                                  │  INSERT ON CONFLICT      │  │
 │                                  │   (leaf_hash, keyword)   │  │
 │                                  │   → matched_certificates │  │
 │                                  │  UPDATE monitor_state    │  │
 │                                  └──────────────────────────┘  │
 └────────────────────────────────────────────────────────────────┘
                                      ▲
                  /api/v1/{keywords|matches|status|export.csv}
                                      │
                             ┌────────┴──────────┐
                             │ frontend (React)  │
                             │ react-query poll  │
                             └───────────────────┘
```

Step by step:

1. `GET /ct/v1/get-sth` → discover the current `tree_size`.
2. Compute the window `[end - CT_BATCH_SIZE + 1, end]`.
3. `GET /ct/v1/get-entries?start=...&end=...` → array of base64 `leaf_input`s.
4. Each leaf is decoded as a `MerkleTreeLeaf` (TLS struct) via
   `certificate-transparency-go`, then parsed to `x509.Certificate`.
5. CN + `DNSNames` + Issuer + `NotBefore/NotAfter` are extracted.
6. **Matcher** runs `strings.Contains(lower(target), lower(keyword))` for every
   `(certificate, keyword)` pair and emits one `Match` per keyword it hits.
7. `INSERT ... ON CONFLICT (leaf_hash, keyword_id) DO NOTHING` — idempotent
   persistence, so restarts and overlapping batches never duplicate rows.
8. `monitor_state` is updated with `last_tree_size`, `last_cycle_at`,
   `processed`, `matched` and `last_error`. The frontend polls `/api/v1/status`
   and re-renders the banner + counters.

- The **poller** runs in its own goroutine on `CT_POLL_INTERVAL`.
- `get-sth` yields the tree size; the last `CT_BATCH_SIZE` entries are pulled
  with `get-entries` and decoded via
  [`certificate-transparency-go`](https://github.com/google/certificate-transparency-go)
  (handles `MerkleTreeLeaf` TLS decoding and precertificate parsing).
- Only certificates whose CN or DNS SAN contains a keyword are persisted.
- Matches are deduplicated by `(log_index, domain, matched_keyword)`.
- Monitor state is kept in a single row of `monitor_state` so restarts report
  their last cycle accurately.

### REST API

All endpoints live under `/api/v1` and return JSON (except CSV export). Errors
follow an envelope: `{"error":{"code":"...","message":"..."}}`.

| Method | Path                     | Description                              |
| ------ | ------------------------ | ---------------------------------------- |
| GET    | `/healthz`               | Liveness probe                           |
| GET    | `/api/v1/keywords`       | List keywords                            |
| POST   | `/api/v1/keywords`       | Add keyword (`{ "value": "paypal" }`)    |
| DELETE | `/api/v1/keywords/{id}`  | Remove keyword                           |
| GET    | `/api/v1/matches`        | Paginated matches (`limit`, `offset`, `q`) |
| GET    | `/api/v1/status`         | Monitor status + counters                |
| GET    | `/api/v1/export.csv`     | CSV download of all matches              |

### Database Schema

See [`backend/migrations/0001_init.up.sql`](backend/migrations/0001_init.up.sql).

- `keywords` — the user-defined list (`value CITEXT UNIQUE`).
- `matched_certificates` — one row per `(log_index, domain, matched_keyword)`.
- `monitor_state` — singleton row with the last cycle's stats.

---

## 5. Implemented Features

- [x] Go backend polls `get-sth` + `get-entries` every 60 s (configurable) in
      batches of 100 entries (configurable).
- [x] CN + DNS SAN parsing against user-defined keywords (case-insensitive,
      substring).
- [x] PostgreSQL schema for keywords, matched certificates, and monitor state.
- [x] REST API between Go backend and React frontend (typed on both ends).
- [x] React + TypeScript + Tailwind dashboard.
- [x] Keyword management UI with add / remove / view and persistence.
- [x] Matched certificates list with row-level highlight (domain, issuer, date,
      matched keyword).
- [x] Monitor status banner with processed / matched counters + active
      indicator.
- [x] CSV export endpoint + frontend download button (bonus).
- [x] Docker Compose orchestration (Postgres + migrations + backend + frontend).
- [x] Backend tests (`go test ./...`) and frontend tests (Vitest + RTL + MSW).
- [x] All configuration through environment variables (no secrets committed).

---

## 6. Design Decisions

- **No web framework in Go.** The project uses the Go 1.22+ `ServeMux` pattern
  routing (`GET /api/v1/keywords`) with three small middlewares (logging,
  recovery, CORS). This keeps the dependency surface small and matches the
  preference in [`backend/AGENTS.md`](backend/AGENTS.md).
- **CT parsing via `certificate-transparency-go`.** Hand-rolling RFC 6962
  TLS-encoded `MerkleTreeLeaf` and precertificate decoding is error-prone; the
  library is the reference implementation and we still own the storage and
  matcher logic.
- **Matcher is a separate package.** CN and DNS SANs are normalized
  (trimmed + lowercased) and deduplicated per `(domain, keyword)` pair so one
  certificate can report multiple hits without duplicate rows.
- **Dedupe at the DB layer.** `UNIQUE (log_index, domain, matched_keyword)` with
  `ON CONFLICT DO NOTHING` makes re-polling idempotent — useful since we fetch
  the last N entries every cycle regardless of tree growth.
- **State survives restarts.** A single-row `monitor_state` stores the last
  tree size and cycle outcome so the status banner is accurate even immediately
  after boot.
- **React Query for server state.** Three polled endpoints benefit from a
  cache; pulling Redux/Zustand for this scale would be overkill.
- **Row highlighting via Tailwind utilities.** Matched rows use `bg-danger-50`
  + a pill-shaped keyword badge + a leading dot for fast visual scanning.
- **API error envelope.** Every 4xx/5xx response carries `{error:{code,message}}`
  so the frontend can distinguish validation errors (surfaced inline) from
  generic failures (surfaced in a banner).

### Ambiguities Resolved

- "Last 100 entries" is interpreted as the `[treeSize - 100, treeSize - 1]`
  window each cycle.
- Pre-certificates (CT log entry type 1) are accepted and their TBS
  certificate is used for CN/SAN extraction, matching the behavior of public
  monitors.
- Keyword comparison is case-insensitive and substring-based — this favours
  recall over precision, which is the right trade-off for a brand-protection
  alerting tool.

---

## 7. Limitations & Known Bugs

- **No auth.** Anyone who can reach the backend can manage keywords. Adding
  token-based auth or putting the service behind a reverse proxy is
  straightforward but out of scope for the PoC.
- **Polling vs tailing.** The poller always looks at the last N entries. On a
  very busy log it can miss entries between cycles if growth exceeds
  `CT_BATCH_SIZE` per `CT_POLL_INTERVAL`. A production version should persist
  the last processed index and walk forward in overlapping windows.
- **No rate-limit aware back-off.** The client honors context timeouts but does
  not parse `Retry-After` headers. A Google-style token bucket + jittered
  back-off belongs here for 24/7 operation.
- **Substring matching only.** False positives for short keywords like `bank`
  are likely. A follow-up would add label-level matching (e.g., only compare
  against eTLD+1 labels or use Levenshtein against a curated brand list).
- **CSV export streams all rows.** For a real deployment we should cap the
  export or paginate by date range.
- **Frontend test runner quirk.** Vitest is pinned to a single-thread pool to
  avoid a Node 20.19 + tinypool cleanup bug unrelated to our code.

### Running Tests

```bash
# Backend
cd backend && go test ./... -race -cover

# Frontend
cd frontend && pnpm test --run

# Everything
make test
```

### Handy Make Targets

```bash
make up             # docker compose up -d --build
make logs           # tail all services
make test           # backend + frontend tests
make lint           # gofmt, go vet, eslint, tsc --noEmit
make clean          # down + remove volumes
```

### Troubleshooting

**`make up` fails during the frontend build with `EAI_AGAIN registry.npmjs.org`.**
BuildKit's default bridge network sometimes can't resolve DNS even when the host can.
Both `backend` and `frontend` build blocks set `network: host` in
`docker-compose.yml` / `docker-compose.override.yml` to route package fetches through
the host's resolver. If you disable that, expect intermittent `EAI_AGAIN`/`ETIMEDOUT`
errors from `npm`/`go mod download` inside the image.

The frontend container uses the `npm` that ships with `node:20-alpine` (not corepack/pnpm)
so a single-hop install with retries works out of the box. Host development still uses
`pnpm` as declared in `package.json`.

**`Monitor idle` with `Last error: get-sth: status 404`.**
`CHALLENGE.md` suggests `log.sycamore.ct.letsencrypt.org/2026h1/`, but **Sycamore is a
Sunlight log** (tiles + signed `checkpoint`) — it does NOT expose the RFC 6962
`/ct/v1/get-sth` and `/ct/v1/get-entries` endpoints this PoC consumes (that's what
`backend/AGENTS.md` asks for). We default `CT_LOG_BASE_URL` to Cloudflare's
`nimbus2026`, a public RFC 6962 log. Any RFC 6962 log works — to switch, set:

```bash
CT_LOG_BASE_URL=https://ct.cloudflare.com/logs/nimbus2026/
```

Supporting Sunlight would require a second client (tile-based), which is outside the
PoC scope.
