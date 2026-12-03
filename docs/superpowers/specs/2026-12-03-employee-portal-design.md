# Employee Portal — Design

Date: 2026-12-03
Deadline: 2026-12-03 22:00 (+07)

## Intent

Take-home assignment for Humanica (Full Stack Developer). A simple employee portal where a
logged-in employee views and edits their own profile. The repo is submitted as a private GitHub
repo; in the interview the candidate presents the code, gives a live demo, and refactors/debugs
live. Therefore the code must be **small, explicit, and easy to explain** — clarity beats
feature count.

## Requirements (from assignment)

- View profile: first name, last name, profile photo, contact info (mobile phone, email,
  address), skills.
- Edit profile:
  - First/last name are read-only (enforced server-side: no endpoint can change them).
  - Upload profile photo.
  - Contact info fields are updated **separately** (phone, email, address each saved on its own).
  - Skills: multi-select from a list of options (e.g. Go, React, Flutter, CI/CD). The option list
    is **configuration**, not hardcoded.
- Change history: user sees every profile change from the past N days, N configurable
  (default 7).

## Goals / Non-goals / Anti-goals

- Goals: all requirements above; real login with multiple seeded employees; deployed public URL;
  GitHub Actions CI/CD; one-command local dev; README explaining decisions.
- Non-goals: admin UI, user registration, password reset, editing other employees, i18n.
- Anti-goals: clever abstractions/magic that make live debugging hard; deleting history older
  than N days (N is a *display* window, history is kept).

## Stack (decided)

- Backend: Go 1.26, Fiber v2, `pgx/v5` (pgxpool) with hand-written SQL, Air for hot reload
  (dev only), `golang-migrate` for migrations, JWT (`golang-jwt/jwt/v5`), bcrypt.
- Frontend: Next.js (App Router, TypeScript), shadcn/ui, Tailwind, TanStack Query,
  react-hook-form + zod, sonner toasts.
- DB: PostgreSQL 16.
- Deploy: Vercel (frontend), Render via Dockerfile (backend), Neon (Postgres).
- CI/CD: GitHub Actions.

## Approaches considered

- **DB: PostgreSQL (chosen)** vs MongoDB. Data is relational (employees ↔ skills ↔ history),
  skills need referential integrity against the configured list, and "update + write history"
  must be atomic. Postgres gives FKs and transactions out of the box; Mongo transactions need a
  replica set. Postgres chosen.
- **DB access: pgx + raw SQL (chosen)** vs GORM (too much hidden behavior for live debugging) vs
  sqlc (extra codegen step under a tight deadline).
- **Photo storage: Postgres `bytea` behind a `PhotoStore` interface (chosen)** vs S3/R2 (extra
  infra) vs local disk (lost on redeploy on Render). Max 2 MB, jpeg/png/webp. Swap to S3 later
  by implementing the interface.
- **Auth: login with employee code + password, JWT in httpOnly cookie (chosen)** vs no auth vs
  fake user switcher. Login uses employee `code` (not email) because contact email is editable.

## Data model

```sql
employees (
  id            UUID PK DEFAULT gen_random_uuid(),
  code          TEXT UNIQUE NOT NULL,      -- login id, e.g. EMP001
  password_hash TEXT NOT NULL,
  first_name    TEXT NOT NULL,
  last_name     TEXT NOT NULL,
  phone         TEXT NOT NULL DEFAULT '',
  email         TEXT NOT NULL DEFAULT '',
  address       TEXT NOT NULL DEFAULT '',
  photo         BYTEA NULL,
  photo_mime    TEXT NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
)

skills (
  id     SERIAL PK,
  name   TEXT UNIQUE NOT NULL,
  active BOOLEAN NOT NULL DEFAULT true
)

employee_skills (
  employee_id UUID REFERENCES employees(id) ON DELETE CASCADE,
  skill_id    INT  REFERENCES skills(id),
  PRIMARY KEY (employee_id, skill_id)
)

profile_changes (
  id          BIGSERIAL PK,
  employee_id UUID REFERENCES employees(id) ON DELETE CASCADE,
  field       TEXT NOT NULL,        -- phone | email | address | photo | skills
  old_value   JSONB,
  new_value   JSONB,
  changed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
)
INDEX profile_changes (employee_id, changed_at DESC)
```

- Skills config: `config/skills.yaml` (list of names). On startup the backend upserts each name
  as `active=true` and marks names not in the file `active=false` (keeps FK rows valid).
  `GET /api/skills` returns active ones only.
- Seed: migration/seed creates 3 employees (EMP001–EMP003) with a known demo password documented
  in README.
- History values: phone/email/address store strings; skills store array of skill names; photo
  stores `{"updated": true}` marker (no binary in history).
- No-op updates (same value) do not write history.

## API (all under `/api`, JSON, cookie auth except login and health)

| Method | Path | Notes |
|---|---|---|
| GET | `/health` | liveness + DB ping |
| POST | `/auth/login` | `{code, password}` → sets httpOnly cookie `token` (JWT, 24h) |
| POST | `/auth/logout` | clears cookie |
| GET | `/me` | profile incl. skills and `photoUrl` |
| PUT | `/me/contact/:field` | field ∈ phone/email/address, body `{value}`; validates |
| PUT | `/me/photo` | multipart `photo`, ≤2 MB, jpeg/png/webp (sniffed) |
| GET | `/employees/:id/photo` | serves image bytes; 404 if none |
| GET | `/skills` | active skill options |
| PUT | `/me/skills` | `{skillIds: number[]}`; all ids must be active skills |
| GET | `/me/history` | changes within `HISTORY_DAYS`; returns `{days, items[]}` newest first |

Validation: email RFC-ish format; phone `^\+?[0-9 -]{9,15}$`; address ≤ 500 chars; trimmed.
Errors: `{error: {code, message}}` with proper HTTP status (400/401/404/413/415/500).
Every update runs in one transaction: read old value → update → insert `profile_changes`.

## Backend structure

```
backend/
  cmd/api/main.go           wiring: config, db pool, migrations, skills sync, routes
  internal/config/          env + skills.yaml loading
  internal/db/              pool, migrations (embedded)
  internal/auth/            JWT issue/verify, middleware, bcrypt
  internal/profile/         handler.go, service.go, repository.go, photo_store.go
  internal/skill/           repository + sync from config
  internal/httpx/           error responses
  config/skills.yaml
  migrations/
  .air.toml, Dockerfile
```

Config env: `DATABASE_URL`, `JWT_SECRET`, `HISTORY_DAYS` (default 7), `SKILLS_FILE`,
`CORS_ORIGIN`, `PORT`, `COOKIE_SECURE`.

Tests: service-level tests for validation + history writing (against Postgres in CI via service
container); handler test for login and read-only name guarantee.

## Frontend

- `/login` — code + password form.
- `/profile` — card: avatar with upload button (preview, size/type check client side), name with
  lock icon + "read-only" hint, three contact rows each with inline edit/save/cancel, skills
  multi-select (shadcn Popover + Command + Badge) with save.
- `/history` — timeline grouped by day, shows field, old → new, time; header "Last N days".
- Route protection via middleware checking cookie presence; 401 from API → redirect to `/login`.
- `next.config` `rewrites`: `/api/:path*` → `${BACKEND_URL}/api/:path*` so browser is same-origin
  (no CORS / third-party cookie issues on Vercel ↔ Render).
- Loading skeletons, error toasts, empty states, responsive layout.

## Local dev

`docker compose up` → postgres, backend (Air hot reload, source mounted), frontend (`next dev`).

## CI/CD

- `.github/workflows/backend.yml` (paths `backend/**`): `go vet`, `golangci-lint`, `go test`
  with Postgres service; on `main`: trigger Render deploy hook (secret `RENDER_DEPLOY_HOOK`).
- `.github/workflows/frontend.yml` (paths `frontend/**`): lint, typecheck, build. Vercel GitHub
  integration deploys (previews per PR, prod on `main`).
- Migrations run on backend startup (embedded `golang-migrate`).

## Time plan / cut list

11:30–14:30 backend + tests · 14:30–17:30 frontend · 17:30–19:30 CI/CD + deploy ·
19:30–22:00 README + buffer. If late, cut in order: Swagger (not planned), extra tests, history
grouping UI polish.

## Left to the builder

Exact component layout/styling, JWT claim shape, log format, test granularity.
