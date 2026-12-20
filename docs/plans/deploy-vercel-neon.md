# Deploy to Vercel and Neon

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Deployed |
| **Date Created** | 2026-12-20 |
| **Last Updated** | 2026-12-20 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-20 | Initial plan: two Vercel projects in sin1, Neon in Singapore, migrations 001–004 applied |
| 1.1 | 2026-12-20 | Status → Deployed. Definition of Done: health path corrected to `/healthz`. Impacted Files and Code Shape: `OrbHero` falls back to a static aura orb when WebGL is unavailable (the landing page crashed in a browser without WebGL). Verification Plan: WebGL-off check added. |
| 1.2 | 2026-12-20 | Impacted Files: the fallback orb keeps a square aspect, centred, so it stays round on wide screens. |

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
- `GET /healthz` answers on the API; the landing page loads, with or without WebGL; sign-up works.

## Impacted Files

- `backend/src/app/app.go` — listen on `PORT` when set.
- `[NEW] backend/vercel.json` — Go preset, `sin1`, build with `GOFLAGS=-mod=mod`
  (no `go.sum` is committed yet). Reuse check: no Vercel config existed.
- `[NEW] frontend/vercel.json` — Next.js preset, `sin1`.
- `.gitignore`, `backend/.gitignore`, `frontend/.gitignore` — ignore `.env`,
  `.vercel`; keep `frontend/.env.example` tracked.
- `frontend/components/landing/OrbHero.tsx` — catch a failed `WebGLRenderer`
  and show a static CSS orb instead of crashing the page.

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

```tsx
// Before
const renderer = new THREE.WebGLRenderer({ canvas: cv, antialias: true, alpha: true });

// After
let renderer: THREE.WebGLRenderer;
try {
  renderer = new THREE.WebGLRenderer({ canvas: cv, antialias: true, alpha: true });
} catch {
  el.dataset.fallback = "true"; // CSS shows the static aura orb
  return;
}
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
- Landing page in a browser without WebGL shows the static orb, no error page.
- Streaming: a reply streams to completion within the function's max duration.
