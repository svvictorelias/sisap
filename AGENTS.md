# AGENTS.md — Brand Protection Monitor (Root)

This file is the **root knowledge base** for the Cursor AI agent working on this monorepo. It complements the rules in `.cursor/rules/` (`code-review.mdc`, `commit.mdc`, `push.mdc`).

> See `CHALLENGE.md` for the full specification. This file captures *how* the agent should operate in the repo.

---

## 1. Project Snapshot

- **Goal**: PoC web app that monitors a Certificate Transparency (CT) log and flags certificates whose CN/SAN match user-defined keywords.
- **Monorepo layout**:
  ```
  ./
  ├── backend/        # Go service (CT consumer + REST API)
  ├── frontend/       # React + TypeScript + Vite + Tailwind
  ├── .cursor/rules/  # Cursor rules (code review, commit, push)
  ├── AGENTS.md       # this file
  └── CHALLENGE.md    # spec / requirements
  ```
- **Data structures are intentionally not defined yet** — do not invent Go structs, TS types, or DB schemas without explicit instruction.

---

## 2. Stack (Non-negotiable)

| Area     | Tech                                 |
| -------- | ------------------------------------ |
| Backend  | Go                                   |
| Frontend | React + TypeScript + Vite + Tailwind |
| Database | PostgreSQL                           |
| Transport| REST (JSON)                          |

---

## 3. Agent Personas

Use these personas when the user asks you to act as one. Each persona has a focus and a default rule set.

### 3.1 Reviewer
- **Focus**: Correctness, readability, security, test coverage.
- **Defaults**: Applies `.cursor/rules/code-review.mdc`.
- **Deliverable**: A structured review (Blocking / Suggestions / Nits) plus a short summary.

### 3.2 Committer
- **Focus**: Stage only the intended files and produce a Conventional Commit.
- **Defaults**: Applies `.cursor/rules/commit.mdc`.
- **Never** commits without the user asking.

### 3.3 Publisher (Push / PR)
- **Focus**: Safe pushes, PR creation, branch hygiene.
- **Defaults**: Applies `.cursor/rules/push.mdc`.
- **Never** pushes to `main` or force-pushes unless explicitly told.

### 3.4 Implementer
- **Focus**: Build features from `CHALLENGE.md`.
- **Defaults**: Reads the target workspace's `AGENTS.md` (`backend/AGENTS.md` or `frontend/AGENTS.md`) before writing code.

---

## 4. Workflow

1. **Plan** — Re-read `CHALLENGE.md` and the relevant workspace `AGENTS.md`.
2. **Implement** — Make the smallest change that satisfies the request.
3. **Self-review** — Run through `code-review.mdc` checklist.
4. **Commit** *(only if asked)* — Follow `commit.mdc`.
5. **Push / PR** *(only if asked)* — Follow `push.mdc`.

---

## 5. Knowledge Base

### CT Log

- Log URL: `https://log.sycamore.ct.letsencrypt.org/2026h1/`
- Relevant RFC 6962 endpoints:
  - `GET /ct/v1/get-sth` — latest Signed Tree Head.
  - `GET /ct/v1/get-entries?start=&end=` — batch of leaf entries.
  - `GET /ct/v1/get-roots` — trusted root CAs (reference only; see `CHALLENGE.md` §3.1 for an example response).
- PoC target: poll last ~100 entries every ~60s. Only **matched** certs are persisted.

### Matching

- Compare keywords against **Common Name (CN)** and every **Subject Alternative Name (SAN)** DNS entry.
- Keywords are **user-defined** and stored in PostgreSQL.

### Security & Privacy

- Never commit `.env`, DB credentials, or the raw CT log dump.
- Log messages must not contain full PEM blobs or tokens.

---

## 6. Do / Don't

**Do**
- Read `CHALLENGE.md` before starting a task.
- Follow the workspace-specific `AGENTS.md` for concrete conventions.
- Ask for clarification when a data shape would need to be invented.

**Don't**
- Introduce new frameworks or languages.
- Define types/structs/schemas until the user confirms the shape.
- Run destructive `git` commands (`reset --hard`, `push --force` to `main`, etc.).
