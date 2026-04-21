# AGENTS.md — Backend

Knowledge base and conventions for the **Golang** service (CT log consumer + REST API). See the root `AGENTS.md` for cross-cutting rules and `../CHALLENGE.md` for the full spec.

> Structs, DB schema, and API payload shapes are **not defined yet**. Do not invent them without explicit instruction.

---

## 1. Stack

- **Language**: Go (latest stable).
- **HTTP**: standard library (`net/http`) unless a router is explicitly requested (Chi/Gin/Echo decided later).
- **DB**: PostgreSQL via `database/sql` + `pgx`, or `sqlc` — to be confirmed.
- **CT log client**: standard `net/http` + `encoding/json` + `crypto/x509`. Consider `google/certificate-transparency-go` only if justified.
- **Testing**: `testing` package + `testify` optional; **no real network calls** in unit tests.

---

## 2. Folder Layout (target)

```
backend/
├── cmd/
│   └── server/       # main entrypoint
├── internal/
│   ├── ct/           # CT log client + poller
│   ├── match/        # keyword matching
│   ├── http/         # handlers, router, middleware
│   ├── storage/      # PostgreSQL repository
│   └── config/       # env loading
├── migrations/       # SQL migrations
├── go.mod
└── go.sum
```

Keep packages **small and cohesive**. `internal/` for non-exported code. `cmd/` for binaries only.

---

## 3. Coding Rules

- **Idiomatic Go**: short names in tight scopes, exported names for public API, `gofmt` + `go vet` clean.
- Every exported function/type has a **godoc comment** starting with its name.
- **Return errors, don't panic.** Wrap with `fmt.Errorf("...: %w", err)` for context.
- All I/O takes a `context.Context` and respects cancellation/timeouts.
- No global state except a configured logger.
- Prefer **interfaces at the consumer side**, not defined next to implementations.

### HTTP Layer

- Handlers: parse → validate → call service → respond. No business logic in handlers.
- Always set `Content-Type` and proper status codes.
- Standard error envelope (shape TBD — do not define until confirmed).

### CT Log Consumer

- Poll interval and batch size come from **config**, not hardcoded.
- Use `context.WithTimeout` for every outbound request.
- Respect RFC 6962; parse leaf input → X.509 cert; extract **CN** and **DNS SANs**.
- Only persist certs that **match** a configured keyword.

### Persistence

- Queries parameterized — **no string concatenation**.
- Migrations are **forward-only** and idempotent.
- Indexes on keyword lookup columns and matched cert dedupe keys.

### Logging

- Structured logs (`log/slog` preferred). Fields: `component`, `cycle_id`, `cert_count`.
- **Never** log full PEM blobs, private data, or secrets.

---

## 4. Agent Personas (backend-specific)

### Service Implementer
- Builds against `CHALLENGE.md` §3.1/§3.2.
- Keeps layers separated: transport / service / repo / client.

### Go Reviewer
- Checks: error wrapping, context propagation, goroutine leaks, SQL safety, test determinism.

### Schema Guard
- Reviews any proposed DB/API shape. **Must ask** before introducing a new type or table.

---

## 5. Workflow

1. `go mod tidy` after dependency changes.
2. Dev: `go run ./cmd/server`.
3. Before committing:
   - `gofmt -l .` → must be empty.
   - `go vet ./...`
   - `go test ./...`
4. Migrations applied via chosen tool (TBD: `migrate`, `goose`, or `tern`).

---

## 6. Knowledge Base

### CT Log Endpoints (RFC 6962)

- `GET /ct/v1/get-sth` — returns `tree_size`; use it to derive the window for `get-entries`.
- `GET /ct/v1/get-entries?start=N&end=M` — returns a batch of `leaf_input` + `extra_data`.
- `GET /ct/v1/get-roots` — list of accepted root CAs (see `CHALLENGE.md` §3.1 for an example response).

PoC polling target: last ~**100 entries** every ~**60 seconds**.

### Parsing Pipeline

1. Base64-decode `leaf_input` → `MerkleTreeLeaf`.
2. Extract the leaf certificate (or pre-cert) DER.
3. `x509.ParseCertificate` → read `Subject.CommonName` and `DNSNames`.
4. Run keyword match (case-insensitive, substring OK for PoC).
5. Persist match + metadata (issuer, not-before/after, matched keyword, log index).

### Config (env vars — names TBD)

- CT log base URL
- Poll interval
- Batch size
- PostgreSQL DSN
- HTTP listen address

---

## 7. Do / Don't

**Do**
- Wrap errors with context (`%w`).
- Thread `context.Context` through every call.
- Validate request payloads server-side.

**Don't**
- Add frameworks without justification.
- Block the poller — run it in its own goroutine with graceful shutdown.
- Commit `.env`, DB dumps, or local build artifacts.
