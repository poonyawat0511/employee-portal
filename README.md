# Employee Portal

A small full-stack portal where a logged-in employee views and edits their own profile: contact
info, profile photo, skills, and a change history. Take-home for Humanica (Full Stack Developer).

- **Backend:** Go 1.26, Fiber v2, pgx/v5 (raw SQL), golang-migrate, JWT + bcrypt
- **Frontend:** Next.js 16 (App Router, TypeScript), shadcn/ui, Tailwind, TanStack Query, react-hook-form + zod
- **Database:** PostgreSQL 16
- **Deploy:** Vercel (frontend), Render (backend, Docker), Neon (Postgres); CI/CD on GitHub Actions

## Live

| | URL |
|---|---|
| App | https://portal.poonyawat-develop.site |
| API | https://api.poonyawat-develop.site (health: `/api/health`) |

Sign in with a [demo account](#demo-accounts). The backend runs on Render's free tier and sleeps
when idle, so the first request can take 30-60 s.

## Run locally

```bash
docker compose up --build
```

Open http://localhost:3000. Compose starts Postgres, the backend (Air hot reload, source mounted)
and the frontend (`next dev`). Migrations and the skills sync run automatically at backend startup.

Without Docker for the apps (Postgres still needed, see `.env.example`):

```bash
make run-backend    # go run ./cmd/api   (export the vars from .env.example first)
make run-frontend   # next dev on :3000
```

### Demo accounts

| Code | Password |
|---|---|
| `EMP001`, `EMP002`, `EMP003` | `Passw0rd!` |

Login uses the employee **code**, not email, because the contact email is editable.

## Configuration (backend env)

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | required | Postgres connection string (Neon: add `sslmode=require`) |
| `JWT_SECRET` | required | HMAC secret for the auth cookie |
| `HISTORY_DAYS` | `7` | Display window for change history |
| `SKILLS_FILE` | `config/skills.yaml` | Skill options (configuration, not code) |
| `CORS_ORIGIN` | `http://localhost:3000` | Allowed browser origin |
| `PORT` | `8080` | Listen port |
| `COOKIE_SECURE` | `false` | Set `true` in production (HTTPS) |
| `MAX_PHOTO_MB` | `2` | Largest photo upload, whole MB (also sizes the request body limit) |

Frontend env:

| Variable | Default | Purpose |
|---|---|---|
| `BACKEND_URL` | `http://localhost:8080` | Where `/api/*` is proxied to |
| `NEXT_PUBLIC_MAX_PHOTO_MB` | `2` | Client-side photo size check; keep equal to the backend's `MAX_PHOTO_MB`. Inlined at build time, so redeploy after changing |

Other fixed values (app name, routes, accepted photo types) live in `frontend/src/lib/constants.ts`.

To change the skill list, edit `backend/config/skills.yaml` and restart: names are upserted as
active, names removed from the file are marked inactive (existing employee rows stay valid).
A removed skill is hidden from profiles and dropped from the employee on their next skills save
(recorded in history).

## Architecture and decisions

### Backend layout

One module per feature; each module has the same layers.

```
backend/
  cmd/api/main.go        # load config, migrate, sync skills, start Fiber
  config/                # env config, DB connect + embedded migrations, skills.yaml
  middleware/auth.go     # JWT cookie check, sets the employee id
  routes/routes.go       # builds repos -> services -> controllers, mounts every module
  modules/
    auth/      controller/ service/ repo/ routes/          POST /auth/login, /auth/logout
    employee/  controller/ service/ repo/ model/ routes/   GET /me, PUT /me/contact/:field
    photo/     controller/ service/ repo/ routes/          PUT /me/photo, GET /employees/:id/photo
    skill/     controller/ service/ repo/ model/ routes/   GET /skills, PUT /me/skills
    history/   controller/ service/ repo/ model/ routes/   GET /me/history
  pkg/                   # apperr, httpx (error envelope), dbx (tx helper), token (JWT), testutil
```

- `controller` parses the request and writes the response; `service` holds the rules and opens
  transactions; `repo` is SQL only; `model` is the JSON shape.
- Dependencies are passed through constructors (no global DB), so tests build a module against the
  test database and `PhotoStore` can be swapped.
- Modules call each other only through repos/services, one way: `employee`, `photo` and `skill`
  write history through `history/repo` inside their own transaction; `photo` returns the updated
  profile through `employee/service`.

### Decisions

- **Postgres over MongoDB.** The data is relational (employees, skills, history), skills need
  referential integrity against the configured list, and "update + write history" must be atomic.
  Postgres gives FKs and transactions out of the box.
- **pgx + hand-written SQL** over GORM/sqlc: no hidden behavior, easy to read and debug live, no
  codegen step.
- **Photos in `bytea` behind a `PhotoStore` interface.** Max `MAX_PHOTO_MB` (default 2 MB), jpeg/png/webp (content-sniffed,
  not trusting the extension). No extra infra and survives Render redeploys; swapping to S3/R2
  means implementing the interface.
- **Code-based login, JWT in an httpOnly cookie** (24h). Real multi-employee login with three
  seeded accounts.
- **Rewrites proxy, same-origin cookies.** The browser only talks to the Vercel domain;
  `next.config.ts` rewrites `/api/*` to the Render backend. The `token` cookie is therefore
  first-party on the Vercel domain: no CORS in the browser and no third-party-cookie blocking
  (Safari/Chrome) between Vercel and Render.
- **Auth guard in `src/proxy.ts`** (Next 16's replacement for `middleware.ts`) redirects
  unauthenticated users to `/login`; an API 401 also redirects.
- **Name fields are read-only server-side:** no endpoint can change first/last name.
- **Contact fields saved separately:** `PUT /api/me/contact/:field` per phone/email/address.
- **History is a display window, not retention.** Every change (phone, email, address, photo,
  skills) writes a `profile_changes` row in the same transaction as the update. `HISTORY_DAYS` only
  limits what is shown; nothing is deleted. No-op updates write nothing. Photo history stores a
  marker, never binary.
- **Migrations are embedded** and run at backend startup, so a deploy needs no extra step.

## API

All under `/api`, JSON, cookie auth except login and health. Errors: `{error: {code, message}}`.

| Method | Path | Notes |
|---|---|---|
| GET | `/health` | liveness + DB ping |
| POST | `/auth/login` | `{code, password}`; sets httpOnly cookie |
| POST | `/auth/logout` | clears cookie |
| GET | `/me` | profile with skills and `photoUrl` |
| PUT | `/me/contact/:field` | `field` is `phone`, `email` or `address`; body `{value}` |
| PUT | `/me/photo` | multipart `photo`, max `MAX_PHOTO_MB` (2 MB), jpeg/png/webp |
| GET | `/employees/:id/photo` | image bytes, 404 if none |
| GET | `/skills` | active skill options |
| PUT | `/me/skills` | `{skillIds: number[]}` |
| GET | `/me/history` | changes in the last `HISTORY_DAYS`, newest first |

## Testing

```bash
make test        # cd backend && go test -p 1 ./...
make lint        # go vet, golangci-lint, eslint, tsc
```

Backend tests run against a real Postgres (`TEST_DATABASE_URL`, e.g.
`postgres://portal:portal@localhost:5433/portal_test?sslmode=disable`; compose creates the
`portal_test` database). Compose publishes Postgres on host port 5433 to avoid clashing with a local Postgres on 5432. They share one database, hence `-p 1`. Covered: validation, history
writing, rollback when saving a photo fails, photo rules, skills sync, login, and the read-only-name guarantee.

### API smoke test (Postman / Newman)

`docs/postman/` has a Postman collection (22 requests with assertions, happy paths and error
cases) plus two environments: `local` (:8080) and `production` (the live API). Import them into Postman, set the working directory to
`docs/postman` for the photo uploads, and run it top to bottom. Or from the CLI, with the
backend running on :8080:

```bash
cd docs/postman
npx newman run employee-portal.postman_collection.json \
  -e employee-portal.local.postman_environment.json --working-dir .
```

Use `-e employee-portal.production.postman_environment.json` to run it against the live API.
It changes EMP001's demo data in whichever environment it targets.

## CI/CD

- `.github/workflows/backend.yml` (paths `backend/**`): `go vet`, `golangci-lint`,
  `go test -p 1 -race` with a Postgres 16 service container. On push to `main`, the `deploy` job
  calls the Render deploy hook (`RENDER_DEPLOY_HOOK` secret).
- `.github/workflows/frontend.yml` (paths `frontend/**`): `npm ci`, lint, `tsc --noEmit`, build
  (Node 22). Deployment is Vercel's GitHub integration (preview per PR, production on `main`).

## Deployment

One-time setup, in order.

**1. GitHub.** Create a private repo, push this project. Workflows run on push.

**2. Neon (database).**
1. neon.tech, create a project (Postgres 16), database `portal`.
2. Dashboard, Connect, copy the connection string; make sure it ends with `?sslmode=require`.
   This is `DATABASE_URL` for Render.

**3. Render (backend).**
1. New, Web Service, connect the GitHub repo.
2. Runtime: **Docker**. Root Directory: `backend`. Dockerfile path: `Dockerfile`.
3. Advanced, Health Check Path: `/api/health`. Auto-Deploy: **Off** (deploys come from the CI hook).
4. Environment variables:
   - `DATABASE_URL` = Neon string (with `sslmode=require`)
   - `JWT_SECRET` = long random string (`openssl rand -hex 32`)
   - `COOKIE_SECURE` = `true`
   - `CORS_ORIGIN` = optional in production: the browser only talks to Vercel (rewrite proxy), so CORS never applies. Keep it for local/direct access; if set, use your Vercel URL without a trailing slash
   - `HISTORY_DAYS` = `7` (optional; `SKILLS_FILE` and `PORT` are preset in the image)
5. Create the service. Then Settings, Deploy Hook, copy the URL.

**4. Vercel (frontend).**
1. Add New, Project, import the repo.
2. Root Directory: `frontend`. Framework: Next.js (auto-detected).
3. Environment variable: `BACKEND_URL` = Render URL, e.g. `https://employee-portal-api.onrender.com` (no trailing slash, no `/api`).
4. Deploy. (Optionally copy the production URL into Render's `CORS_ORIGIN`.)

**5. GitHub secret.** Repo, Settings, Secrets and variables, Actions, New repository secret:
`RENDER_DEPLOY_HOOK` = the Render deploy hook URL.

**6. Verify.** Push to `main`; both workflows should go green and the backend job triggers a
Render deploy. Open the Vercel URL and run the walkthrough below. (Render free tier sleeps when
idle: the first request can take ~30-60 s.)

Tips:
- Before a demo, wake the backend by opening https://api.poonyawat-develop.site/api/health.
- Custom domains: `portal.` (Vercel) and `api.` (Render) are CNAME records in Cloudflare, set to
  **DNS only** so Vercel and Render can issue TLS certificates. Vercel's `BACKEND_URL` is
  `https://api.poonyawat-develop.site`.
- Vercel deploys do not wait for GitHub CI unless "wait for checks" is enabled for the project.

## Live demo walkthrough

- [ ] Log in as `EMP001` / `Passw0rd!`
- [ ] Confirm first/last name are shown read-only
- [ ] Edit phone, save; edit email, save; edit address, save (each independently)
- [ ] Upload a profile photo (try a bad type or over 2 MB to see validation)
- [ ] Choose skills from the list and save
- [ ] Open History: see each change as old to new, grouped by day
- [ ] Log out; confirm `/profile` redirects to `/login`

## Known limitations

- The photo cache-buster uses `updated_at` (seconds), so two changes within one second share a URL.
- Re-uploading the same photo still records a history row.
- Any logged-in employee can fetch any employee's photo by id.
- No rate limiting on login.

## Future work

- Photos to S3/R2 via `PhotoStore` (and thumbnails)
- Admin UI for the skill list (today: `skills.yaml`)
- Pagination for history
- Rate limiting on login, password change/reset
