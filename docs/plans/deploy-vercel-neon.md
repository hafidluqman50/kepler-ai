# Deploy to Vercel and Neon

| | |
|---|---|
| **Version** | 1.0 |
| **Status** | In progress |
| **Date Created** | 2026-12-20 |
| **Last Updated** | 2026-12-20 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-20 | Initial plan: two Vercel projects in sin1, Neon in Singapore, migrations 001–004 applied |

## Problem Statement

Kepler only ran locally. It needs a public frontend and API with a managed
Postgres, close to Indonesian users.

## Definition of Done

- Neon project `keplerai` (Postgres 17, `aws-ap-southeast-1`), database
  `keplerai`, migrations 001–004 applied.
- GitHub repo `hafidluqman50/kepler-ai` with the code on `main`.
- Vercel project `kepler-api`: root `backend`, Go preset, region `sin1`,
  env `DATABASE_URL`, `JWT_SECRET`, `ENCRYPTION_KEY` (sensitive),
  `APP_ENV=production`, `CORS_ALLOWED_ORIGINS` = the web URL.
- Vercel project `kepler-web`: root `frontend`, Next.js, region `sin1`,
  env `NEXT_PUBLIC_API_URL` = the API URL.
- `GET /health` answers on the API; the landing page loads; sign-up works.

## Impacted Files

- `backend/src/app/app.go` — listen on `PORT` when set.
- `[NEW] backend/vercel.json` — Go preset, `sin1`, build with `GOFLAGS=-mod=mod`
  (no `go.sum` is committed yet). Reuse check: no Vercel config existed.
- `[NEW] frontend/vercel.json` — Next.js preset, `sin1`.
- `.gitignore`, `backend/.gitignore`, `frontend/.gitignore` — ignore `.env`,
  `.vercel`; keep `frontend/.env.example` tracked.

## Code Shape

```go
// Before
addr := config.GetEnv("LISTEN_ADDR")
if addr == "" { addr = ":8080" }

// After
addr := config.GetEnv("LISTEN_ADDR")
if port := config.GetEnv("PORT"); port != "" { addr = ":" + port }
if addr == "" { addr = ":8080" }
```

## Flowchart

```mermaid
flowchart LR
  Push[git push main] --> VW[kepler-web build]
  Push --> VA[kepler-api build]
  VA -->|DATABASE_URL| Neon[(Neon sin)]
  VW -->|NEXT_PUBLIC_API_URL| VA
```

## Verification Plan

- `GOFLAGS=-mod=mod go build -ldflags '-s -w' -o server .` succeeds with Go 1.27.4.
- After deploy: build logs clean; `GET https://<api>/health` returns 200;
  register a user on the web URL; prompt preview loads for a chat.
- Streaming: a reply streams to completion within the function's max duration.
