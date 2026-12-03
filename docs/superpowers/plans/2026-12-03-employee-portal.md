# Employee Portal Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Employee self-service portal: login, view/edit own profile (photo, contact fields one at a time, configured skills), view change history of last N days; deployed with CI/CD.

**Architecture:** Monorepo. `backend/` Go Fiber REST API over Postgres (pgx, raw SQL, embedded migrations), feature packages `auth`, `profile`, `skill`. `frontend/` Next.js App Router + shadcn/ui, proxies `/api/*` to backend via `rewrites` so the browser is same-origin. Every profile mutation writes a `profile_changes` row in the same transaction.

**Tech Stack:** Go 1.26, Fiber v2, pgx/v5, golang-migrate, golang-jwt/v5, bcrypt, yaml.v3, testify · Next.js (TS), Tailwind, shadcn/ui, TanStack Query, react-hook-form, zod, sonner · Postgres 16 · Docker Compose, Air · GitHub Actions, Render, Vercel, Neon.

**Spec:** `docs/superpowers/specs/2026-12-03-employee-portal-design.md`

## Global Constraints

- Go module: `github.com/poonyawat0511/employee-portal/backend`.
- Env: `DATABASE_URL`, `JWT_SECRET`, `HISTORY_DAYS` (default 7), `SKILLS_FILE` (default `config/skills.yaml`), `CORS_ORIGIN`, `PORT` (default 8080), `COOKIE_SECURE` (default false).
- All routes under `/api`. Error body: `{"error":{"code":"<snake_case>","message":"<text>"}}`.
- Auth cookie name `token`, httpOnly, SameSite=Lax, 24h JWT, claim `sub` = employee UUID.
- First/last name: no write path anywhere.
- Photo: ≤ 2 MB (2*1024*1024), types sniffed via `http.DetectContentType` ∈ image/jpeg, image/png, image/webp.
- Validation: phone `^\+?[0-9 -]{9,15}$`; email `net/mail.ParseAddress` and no display name; address ≤ 500 chars; all values trimmed.
- History field names: `phone`, `email`, `address`, `photo`, `skills`. No-op update writes no history.
- Seed employees EMP001–EMP003, demo password `Passw0rd!` (README documents it).
- Deadline 22:00 — if late, cut extra tests before features.

## Review Focus

1. `HISTORY_DAYS` missing, `0`, negative or non-numeric → falls back to 7 (test in Task 1).
2. `PUT /me/skills` with unknown/inactive id or duplicates → 400 for unknown/inactive, duplicates deduped; empty array allowed (clears skills) (test in Task 4).
3. Photo upload > 2 MB or a `.png` that is really text → 413 / 415, DB unchanged (test in Task 5).
4. Expired/forged JWT → 401, and frontend redirects to `/login` instead of showing a broken page (test in Task 2, behavior in Task 7).
5. Contact update with same value after trimming (`" a@b.com "` vs `a@b.com`) → 200, no history row (test in Task 3).

---

### Task 1: Backend skeleton, config, DB, migrations, health, local dev

**Files:**
- Create: `backend/go.mod`, `backend/cmd/api/main.go`, `backend/internal/config/config.go`, `backend/internal/config/config_test.go`, `backend/internal/db/db.go`, `backend/internal/db/migrations/0001_init.up.sql`, `backend/internal/db/migrations/0001_init.down.sql`, `backend/internal/db/migrations/0002_seed.up.sql`, `backend/internal/db/migrations/0002_seed.down.sql`, `backend/internal/httpx/errors.go`, `backend/internal/apperr/apperr.go`, `backend/internal/history/record.go`, `backend/internal/testutil/db.go`, `backend/config/skills.yaml`, `backend/.air.toml`, `backend/Dockerfile.dev`, `docker-compose.yml`, `.gitignore`, `.env.example`

**Interfaces:**
- Produces:
  - `config.Load() (Config, error)`; `Config{DatabaseURL, JWTSecret, SkillsFile, CORSOrigin, Port string; HistoryDays int; CookieSecure bool}`
  - `db.Connect(ctx, url string) (*pgxpool.Pool, error)`; `db.Migrate(url string) error` (migrations embedded via `embed.FS` + `iofs` source)
  - `httpx.Error(c *fiber.Ctx, status int, code, msg string) error`; `httpx.ErrorHandler(c *fiber.Ctx, err error) error` (Fiber global handler, maps `*fiber.Error`, else 500 `internal`)
  - `apperr.ErrValidation`, `apperr.ErrNotFound`, `apperr.ErrTooLarge`, `apperr.ErrUnsupportedType` (sentinels; wrap with `fmt.Errorf("%w: msg", ...)`); `httpx.FromAppErr(c, err) error` maps them to 400 `validation_error` / 404 `not_found` / 413 `too_large` / 415 `unsupported_type`
  - `history.Record(ctx, tx pgx.Tx, employeeID, field string, oldV, newV any) error` (marshals to JSONB, inserts `profile_changes`) — shared by profile and skill packages to avoid an import cycle
  - `testutil.NewDB(t *testing.T) *pgxpool.Pool` — uses `TEST_DATABASE_URL`, runs `db.Migrate`, truncates `profile_changes, employee_skills` and resets seed contact fields; `t.Skip` if env unset.
  - Route `GET /api/health` → `{"status":"ok"}` after `pool.Ping`.

- [ ] **Step 1: Write failing tests** `TestLoad_HistoryDaysDefaults` (table: unset→7, `"0"`→7, `"-3"`→7, `"abc"`→7, `"14"`→14) and `TestLoad_RequiresSecrets` (missing `DATABASE_URL` or `JWT_SECRET` → error).
- [ ] **Step 2: Run** `cd backend && go test ./internal/config/...` — Expected: FAIL (undefined `Load`).
- [ ] **Step 3: Implement `config.Load`**, migrations (schema exactly as spec "Data model" incl. index `profile_changes_emp_time_idx`; seed 3 employees with bcrypt hash of `Passw0rd!` generated once and pasted as literal, names Somchai Jaidee / Suda Rakdee / Anan Meesuk, sample phone/email/address), `db`, `httpx`, `main.go` (Fiber with `ErrorHandler`, logger + recover + CORS(`CORSOrigin`, credentials) middleware, `BodyLimit: 3*1024*1024`), `skills.yaml` (`skills: [Go, React, Flutter, "CI/CD", TypeScript, PostgreSQL, Docker, Kubernetes]`).
- [ ] **Step 4: Compose + Air:** `docker-compose.yml` services `db` (postgres:16, db `portal`, healthcheck), `backend` (Dockerfile.dev with `air`, source mounted, depends on db healthy, env from `.env.example` values), `frontend` (added in Task 7). Database `portal_test` created via `docker-entrypoint-initdb.d` script for tests.
- [ ] **Step 5: Verify** `go test ./...` PASS; `docker compose up db backend` then `curl localhost:8080/api/health` → `{"status":"ok"}`; editing `main.go` triggers Air rebuild.
- [ ] **Step 6: Commit** `feat(backend): skeleton, config, migrations, health, compose`

### Task 2: Auth (login, logout, middleware)

**Files:**
- Create: `backend/internal/auth/jwt.go`, `backend/internal/auth/handler.go`, `backend/internal/auth/middleware.go`, `backend/internal/auth/auth_test.go`
- Modify: `backend/cmd/api/main.go` (register routes)

**Interfaces:**
- Consumes: `config.Config`, `httpx.Error`, `testutil.NewDB`
- Produces:
  - `auth.Issue(secret string, employeeID string, ttl time.Duration) (string, error)`; `auth.Parse(secret, token string) (employeeID string, err error)`
  - `auth.NewHandler(pool *pgxpool.Pool, cfg config.Config) *Handler` with `Login(c)`, `Logout(c)`; `POST /api/auth/login {code,password}` → 200 `{"id":..}` + cookie; wrong creds → 401 `invalid_credentials` (same message for unknown code and bad password)
  - `auth.Middleware(secret string) fiber.Handler` → sets `c.Locals("employeeID", string)`; missing/invalid/expired → 401 `unauthorized`
  - `auth.EmployeeID(c *fiber.Ctx) string`

- [ ] **Step 1: Write failing tests** `TestIssueParse_RoundTrip`, `TestParse_Expired` (ttl `-time.Minute` → error), `TestParse_WrongSecret`, `TestLogin_Success_SetsHttpOnlyCookie` (EMP001/`Passw0rd!`, cookie `token` HttpOnly), `TestLogin_WrongPassword_401`, `TestMiddleware_NoCookie_401` (via `app.Test`).
- [ ] **Step 2: Run** `go test ./internal/auth/...` — Expected: FAIL.
- [ ] **Step 3: Implement** HS256 JWT; bcrypt compare; logout sets expired cookie; `Secure` from `cfg.CookieSecure`.
- [ ] **Step 4: Run** tests — Expected: PASS.
- [ ] **Step 5: Commit** `feat(backend): JWT cookie auth`

### Task 3: Profile read + contact updates with history

**Files:**
- Create: `backend/internal/profile/repository.go`, `backend/internal/profile/service.go`, `backend/internal/profile/handler.go`, `backend/internal/profile/validate.go`, `backend/internal/profile/service_test.go`, `backend/internal/profile/handler_test.go`
- Modify: `backend/cmd/api/main.go`

**Interfaces:**
- Consumes: `auth.Middleware`, `auth.EmployeeID`, `httpx.Error`
- Produces:
  - `type Profile struct{ ID, Code, FirstName, LastName, Phone, Email, Address string; PhotoURL *string; Skills []skill.Skill }` (json camelCase; `PhotoURL` = `/api/employees/{id}/photo?v={updated_at unix}` when photo set)
  - `Repository.Get(ctx, id) (Profile, error)`; `Repository.WithTx(ctx, fn func(pgx.Tx) error) error`; history rows via `history.Record`
  - `Service.UpdateContact(ctx, employeeID, field, value string) (Profile, error)` — field ∉ {phone,email,address} → `apperr.ErrValidation`; `SELECT ... FOR UPDATE` old value, skip if equal, else UPDATE + `history.Record` + bump `updated_at`
  - Routes: `GET /api/me`, `PUT /api/me/contact/:field` body `{value}` → 200 Profile; validation → 400 `validation_error`
  - Note: `Skills` populated via `skill.Repository.ForEmployee` from Task 4 — in this task return empty slice, Task 4 wires it.

- [ ] **Step 1: Write failing tests** `TestUpdateContact_WritesHistory` (phone change → 1 `profile_changes` row with old/new strings), `TestUpdateContact_SameValueAfterTrim_NoHistory`, `TestUpdateContact_InvalidEmail` (`"not-an-email"` → apperr.ErrValidation), `TestUpdateContact_InvalidPhone` (`"12ab"`), `TestUpdateContact_AddressTooLong` (501 chars), `TestUpdateContact_UnknownField` (`"first_name"` → apperr.ErrValidation, name unchanged), `TestHandler_GetMe_ReturnsNames`.
- [ ] **Step 2: Run** `go test ./internal/profile/...` — Expected: FAIL.
- [ ] **Step 3: Implement** per Interfaces; column chosen via a fixed `map[string]string` (no string-concatenated user input in SQL).
- [ ] **Step 4: Run** tests — Expected: PASS.
- [ ] **Step 5: Commit** `feat(backend): profile read and contact updates with history`

### Task 4: Skills config sync + options + employee skills

**Files:**
- Create: `backend/internal/skill/skill.go`, `backend/internal/skill/sync.go`, `backend/internal/skill/handler.go`, `backend/internal/skill/skill_test.go`
- Modify: `backend/internal/profile/repository.go` (fill `Skills`), `backend/cmd/api/main.go` (call `skill.Sync` at startup)

**Interfaces:**
- Consumes: `history.Record`, `apperr`, `config.Config.SkillsFile` (package `skill` must NOT import `profile`; `profile` imports `skill`)
- Produces:
  - `type Skill struct{ ID int; Name string }`
  - `skill.LoadFile(path string) ([]string, error)` (yaml key `skills`, trims, dedupes, errors if empty)
  - `skill.Sync(ctx, pool, names []string) error` — upsert active=true; others active=false
  - `Repository.Active(ctx) ([]Skill, error)` ordered by name; `Repository.ForEmployee(ctx, q pgx-querier, employeeID) ([]Skill, error)`
  - `Service.SetEmployeeSkills(ctx, employeeID string, ids []int) ([]Skill, error)` — dedupe ids; any id not active → `apperr.ErrValidation`; replace rows in tx; history `skills` with old/new sorted name arrays; skip history if set unchanged
  - Routes: `GET /api/skills` → `[]Skill`; `PUT /api/me/skills {skillIds}` → 200 `[]Skill` (frontend then invalidates `["me"]`)

- [ ] **Step 1: Write failing tests** `TestSync_DeactivatesRemoved` (sync [Go,React] then [Go] → React inactive, absent from `Active`), `TestSetSkills_WritesHistoryWithNames`, `TestSetSkills_InactiveID_Rejected`, `TestSetSkills_DuplicateIDs_Deduped`, `TestSetSkills_Empty_Clears`, `TestSetSkills_Unchanged_NoHistory`.
- [ ] **Step 2: Run** `go test ./internal/skill/...` — Expected: FAIL.
- [ ] **Step 3: Implement** per Interfaces.
- [ ] **Step 4: Run** `go test ./...` — Expected: PASS.
- [ ] **Step 5: Commit** `feat(backend): configurable skills and employee skill selection`

### Task 5: Photo upload + serve

**Files:**
- Create: `backend/internal/profile/photo_store.go`, `backend/internal/profile/photo_test.go`
- Modify: `backend/internal/profile/handler.go`, `backend/cmd/api/main.go`

**Interfaces:**
- Produces:
  - `type PhotoStore interface { Save(ctx, tx pgx.Tx, employeeID string, data []byte, mime string) error; Load(ctx, employeeID string) (data []byte, mime string, err error) }`; `NewPGPhotoStore(pool)` (bytea columns)
  - `Service.UpdatePhoto(ctx, employeeID string, data []byte) (Profile, error)` — size > 2 MB → `apperr.ErrTooLarge`; sniffed type not allowed → `apperr.ErrUnsupportedType`; history `photo` old `{"updated":<had photo bool>}` new `{"updated":true}`
  - Routes: `PUT /api/me/photo` (multipart field `photo`) → 200 Profile / 413 `too_large` / 415 `unsupported_type`; `GET /api/employees/:id/photo` (auth required) → bytes with `Content-Type`, `Cache-Control: private, max-age=86400`; 404 `not_found`

- [ ] **Step 1: Write failing tests** `TestUpdatePhoto_PNG_Saved` (8-byte PNG header + data), `TestUpdatePhoto_TooLarge` (2 MB + 1 byte → ErrTooLarge, photo still NULL), `TestUpdatePhoto_FakePNG` (`"hello"` bytes → ErrUnsupportedType), `TestGetPhoto_NotFound_404`.
- [ ] **Step 2: Run** — Expected: FAIL.
- [ ] **Step 3: Implement** per Interfaces.
- [ ] **Step 4: Run** `go test ./...` — Expected: PASS.
- [ ] **Step 5: Commit** `feat(backend): profile photo upload`

### Task 6: History endpoint

**Files:**
- Create: `backend/internal/profile/history.go`, `backend/internal/profile/history_test.go`
- Modify: `backend/internal/profile/handler.go`

**Interfaces:**
- Produces:
  - `type Change struct{ ID int64; Field string; OldValue, NewValue json.RawMessage; ChangedAt time.Time }`
  - `Repository.History(ctx, employeeID string, since time.Time) ([]Change, error)` newest first
  - Route `GET /api/me/history` → `{"days": cfg.HistoryDays, "items": []Change}` (`items` never null)

- [ ] **Step 1: Write failing tests** `TestHistory_ExcludesOlderThanWindow` (insert rows at now-1d and now-8d directly, days=7 → only 1), `TestHistory_OnlyOwnEmployee`, `TestHistory_EmptyIsArray`.
- [ ] **Step 2: Run** — Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./...` — Expected: PASS.
- [ ] **Step 5: Commit** `feat(backend): change history endpoint`

### Task 7: Frontend scaffold, API client, login, auth guard

**Files:**
- Create: `frontend/` via `npx create-next-app@latest frontend --ts --tailwind --eslint --app --src-dir --use-npm --no-turbopack`, then `npx shadcn@latest init` and add `button input label card avatar badge popover command form sonner skeleton separator`
- Create: `frontend/src/lib/api.ts`, `frontend/src/lib/types.ts`, `frontend/src/app/providers.tsx`, `frontend/src/app/login/page.tsx`, `frontend/src/middleware.ts`, `frontend/Dockerfile.dev`
- Modify: `frontend/next.config.ts` (rewrites `/api/:path*` → `${process.env.BACKEND_URL ?? "http://localhost:8080"}/api/:path*`), `docker-compose.yml` (frontend service, `BACKEND_URL=http://backend:8080`)

**Interfaces:**
- Consumes: backend routes above.
- Produces:
  - `types.ts`: `Skill{id:number;name:string}`, `Profile{id,code,firstName,lastName,phone,email,address:string;photoUrl:string|null;skills:Skill[]}`, `Change{id:number;field:"phone"|"email"|"address"|"photo"|"skills";oldValue:unknown;newValue:unknown;changedAt:string}`, `History{days:number;items:Change[]}`
  - `api.ts`: `class ApiError{status:number;code:string;message:string}`; `api<T>(path:string, init?:RequestInit):Promise<T>` (credentials include; on 401 outside `/login` → `window.location.href="/login"`); helpers `login`, `logout`, `getMe`, `updateContact(field,value)`, `uploadPhoto(file)`, `getSkills`, `setSkills(ids)` (returns `Skill[]`), `getHistory`
  - `middleware.ts`: no `token` cookie and path not `/login` → redirect `/login`; `/` → `/profile`
  - `providers.tsx`: QueryClientProvider + `<Toaster/>`

- [ ] **Step 1: Scaffold** and add deps `@tanstack/react-query react-hook-form zod @hookform/resolvers lucide-react date-fns`.
- [ ] **Step 2: Implement** login page (zod: code required, password required; error toast on `invalid_credentials`; success → `/profile`).
- [ ] **Step 3: Verify** `npm run lint && npx tsc --noEmit && npm run build` pass; with compose up, login as EMP001 lands on `/profile` (404 page acceptable until Task 8); wrong password shows toast; clearing cookie and visiting `/profile` redirects to `/login`.
- [ ] **Step 4: Commit** `feat(frontend): scaffold, api client, login`

### Task 8: Profile page

**Files:**
- Create: `frontend/src/app/profile/page.tsx`, `frontend/src/components/app-header.tsx` (nav Profile/History + logout), `frontend/src/components/profile/photo-uploader.tsx`, `frontend/src/components/profile/contact-field.tsx`, `frontend/src/components/profile/skills-picker.tsx`, `frontend/src/components/profile/readonly-name.tsx`

**Interfaces:**
- Consumes: `api.ts` helpers, `Profile`, `Skill`
- Produces:
  - `<ContactField field="phone"|"email"|"address" label value multiline?>` — view mode with pencil; edit mode with input + Save/Cancel; zod rules mirror backend (phone regex, email, ≤500); on success `queryClient.setQueryData(["me"], profile)` + toast; server 400 message shown under field
  - `<PhotoUploader profile>` — Avatar (initials fallback), hidden file input `accept="image/jpeg,image/png,image/webp"`, client check ≤2 MB, preview then upload
  - `<SkillsPicker selected:Skill[]>` — Popover+Command multi-select of `getSkills()`, chosen shown as Badges, Save button enabled only when changed
  - `<ReadonlyName first last>` — lock icon + "Name is managed by HR and cannot be edited"

- [ ] **Step 1: Implement** components and page (skeleton while `getMe` loading; responsive single column on mobile, two columns ≥ md).
- [ ] **Step 2: Verify manually** in browser: edit each contact field independently; invalid email blocked client side; upload 3 MB file → client error; upload png → avatar updates; select skills → saved after reload. `npm run build` passes.
- [ ] **Step 3: Commit** `feat(frontend): profile page`

### Task 9: History page

**Files:**
- Create: `frontend/src/app/history/page.tsx`, `frontend/src/components/history/change-item.tsx`

**Interfaces:**
- Produces: `formatValue(field, value): string` in `change-item.tsx` — skills array → `"Go, React"` or `"(none)"`; photo → `"Photo updated"`; empty string → `"(empty)"`.

- [ ] **Step 1: Implement** page: title "Change history — last {days} days", items grouped by day (`date-fns format(..., "d MMM yyyy")`), each item field label, old → new (old struck-through), time `HH:mm`; empty state "No changes in the last {days} days".
- [ ] **Step 2: Verify** after Task 8 edits, history lists them newest first; `npm run build` passes.
- [ ] **Step 3: Commit** `feat(frontend): change history page`

### Task 10: Production Docker, CI/CD, deploy, README

**Files:**
- Create: `backend/Dockerfile` (multi-stage, `golang:1.26-alpine` → `gcr.io/distroless/static`, copies `config/skills.yaml`), `backend/.golangci.yml`, `.github/workflows/backend.yml`, `.github/workflows/frontend.yml`, `README.md`

**Interfaces:**
- `backend.yml`: on push/PR paths `backend/**`; job `test` with `services.postgres` (postgres:16, db `portal_test`), `TEST_DATABASE_URL` set, steps setup-go (go-version-file), `go vet ./...`, `golangci/golangci-lint-action`, `go test ./... -race`; job `deploy` needs test, `if: github.ref == 'refs/heads/main' && github.event_name == 'push'`, `curl -fsS -X POST "${{ secrets.RENDER_DEPLOY_HOOK }}"`.
- `frontend.yml`: paths `frontend/**`; setup-node 22 with npm cache, `npm ci`, `npm run lint`, `npx tsc --noEmit`, `npm run build`. Deploy via Vercel GitHub integration (root dir `frontend`, env `BACKEND_URL`).
- Render: Docker web service root `backend`, env `DATABASE_URL` (Neon, `sslmode=require`), `JWT_SECRET`, `COOKIE_SECURE=true`, `CORS_ORIGIN` = Vercel URL, auto-deploy off (hook-driven).

- [ ] **Step 1: Write** Dockerfile; verify `docker build backend` succeeds and container serves `/api/health` against compose db.
- [ ] **Step 2: Write** workflows + `.golangci.yml` (default linters); `golangci-lint run` locally clean.
- [ ] **Step 3: User actions** (cannot be automated here): create private GitHub repo and push; create Neon DB, Render service, Vercel project; add `RENDER_DEPLOY_HOOK` secret.
- [ ] **Step 4: Verify** both workflows green on `main`; production login → edit → history works on Vercel URL.
- [ ] **Step 5: Write README:** overview, screenshots, run locally (`docker compose up`), demo accounts, env table, architecture + decisions (Postgres vs Mongo, pgx raw SQL, bytea + `PhotoStore`, code-based login, rewrites proxy, history as display window), API table, testing, CI/CD, future work (S3, admin skill UI, pagination).
- [ ] **Step 6: Commit** `chore: production docker, CI/CD, README`
