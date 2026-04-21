# AGENTS.md — Frontend

Knowledge base and conventions for the **React + TypeScript + Vite + Tailwind** workspace. See the root `AGENTS.md` for cross-cutting rules and `../CHALLENGE.md` for the full spec.

> Types, component props, and API client shapes are **not defined yet**. Do not invent them without explicit instruction.

---

## 1. Stack

- **Bundler / Dev server**: Vite
- **Framework**: React (functional components + hooks)
- **Language**: TypeScript (strict mode expected)
- **Styling**: Tailwind CSS (utility-first, no CSS-in-JS libs)
- **HTTP**: `fetch` (or a thin wrapper); do not pull in heavy clients until justified.
- **Testing**: Vitest + React Testing Library (to be set up).

---

## 2. Folder Layout (target)

```
frontend/
├── src/
│   ├── app/           # app shell, routing, providers
│   ├── features/      # feature-first slices (keywords, monitor, matches, export)
│   ├── components/    # shared presentational components
│   ├── lib/           # API client, utils, hooks
│   └── styles/        # tailwind entry + globals
├── public/
├── index.html
├── vite.config.ts
└── tsconfig.json
```

*Create folders on demand — don't scaffold unused directories.*

---

## 3. Coding Rules

- **Functional components only.** No classes.
- Props and state must be typed; no `any`, no non-null assertions (`!`) unless justified with a comment.
- Co-locate component, its styles (via Tailwind classes), and test file.
- Keep components **presentational**; data fetching goes in hooks under `lib/` or `features/*/hooks`.
- Use **semantic HTML** first, Tailwind classes second.
- Accessibility: label every interactive element; forms need proper `<label htmlFor>` and focus states.

### Tailwind

- Prefer utilities over custom CSS. Extract to `@apply` only for repeated patterns.
- Use design tokens via `tailwind.config` (colors, spacing) — avoid arbitrary values unless necessary.

### State & Data

- Local UI state → `useState` / `useReducer`.
- Server state → a single query layer (hook-based). Decide on React Query vs. plain hooks when the need arises.
- Avoid prop drilling beyond 2 levels — prefer context or a feature hook.

---

## 4. Agent Personas (frontend-specific)

### UI Implementer
- Builds screens from the feature requirements in `CHALLENGE.md` §3.2.
- Must not break accessibility or Tailwind token conventions.

### UI Reviewer
- Checks: type safety, a11y, responsive layout, loading/empty/error states, no unused code.

### API Contract Guard
- Ensures the frontend only consumes documented REST endpoints.
- Flags any shape that needs a new type — **asks** before defining it.

---

## 5. Workflow

1. Run `pnpm install` (or `npm install`) once project is scaffolded.
2. Dev: `pnpm dev` (Vite).
3. Before committing:
   - `pnpm lint`
   - `pnpm typecheck` (or `tsc --noEmit`)
   - `pnpm test`
   - `pnpm build` — production build must succeed.

---

## 6. Knowledge Base

### Feature Surfaces (from `CHALLENGE.md`)

- **Keyword manager** — list, add, remove keywords (persisted server-side).
- **Monitor status** — live indicator + metrics (certs processed / last cycle).
- **Matches dashboard** — table of matched certs (domain, issuer, date, matched keyword) with visual highlighting.
- **CSV export** *(bonus)* — button that hits the backend export endpoint and downloads the file.

### UX Guidelines

- Prominent color highlight for matched rows (e.g., red/amber accent + icon).
- Always show **loading**, **empty**, and **error** states for async views.
- Responsive down to ~360px width.

---

## 7. Do / Don't

**Do**
- Keep bundle lean; justify every new dependency.
- Type the API boundary explicitly once shapes are confirmed.
- Use Tailwind tokens for colors/spacing.

**Don't**
- Invent API response shapes — coordinate with backend first.
- Add global state libraries (Redux, Zustand, …) unless the complexity demands it.
- Commit `.env*`, `dist/`, or `node_modules/`.
