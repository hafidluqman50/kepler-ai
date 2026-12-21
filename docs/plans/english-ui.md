# English UI and Cross-Domain Login Fix

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: all app copy in English, `lang="en"`, English OG image; login from the new web domain (CORS) |
| 1.1 | 2026-12-21 | Definition of Done: CORS part done (API redeployed from 202ab18 with the new origins; a request from kepler-ai-app.vercel.app got 200). Feature Description: example landing copy corrected to the shipped H1 |
| 1.2 | 2026-12-21 | Header: status Done (deployed e4abd85; production landing, auth and app pages in English). Definition of Done: the logo link label “Kepler, beranda” became “Kepler, home” |

## Problem Statement

1. The owner wants the whole web app in English. Every UI string is
   Indonesian, written inline in components (AGENTS.md §3 said so).
2. Signing in from `kepler-ai-app.vercel.app` does nothing: the running API
   deployment still had the old `CORS_ALLOWED_ORIGINS` (only
   `kepler-web-pied.vercel.app`), so the browser blocked the request. Env
   changes only apply to new deployments.

## Definition of Done

- Every user-visible string in `frontend/` is English: pages, components,
  `aria-label`s, placeholders, titles, empty states, errors written by the
  frontend, metadata, OG/Twitter image and alt text. `<html lang="en">`.
- Relative times use `Intl.RelativeTimeFormat("en")`; numbers `en-US`.
- AGENTS.md §3: "App UI copy is English". Character replies still mirror the
  user's language through the prompt; nothing changes in Go.
- No Indonesian words remain (grep check in the verification plan).
- The API is redeployed with the new CORS list, and login works from both
  web domains.

## Feature Description

A straight translation, no i18n layer (the owner asked for English only).
Copy is rewritten in natural English, not word for word: "Lanjutkan cerita"
→ "Continue your story", "Tanpa batas" → "Unrestricted".

## Impacted Files

- `[MODIFY]` `AGENTS.md` §3.
- `[MODIFY]` every file under `frontend/app`, `frontend/components` and
  `frontend/lib` that holds copy (25 files, listed by the grep below).
- `[MODIFY]` `frontend/app/opengraph-image.png`, `twitter-image.png` and their
  `.alt.txt` files.
- No `[NEW]` files.

## Code Shape

Strings only. `lib/time.ts`:
```ts
const rtf = new Intl.RelativeTimeFormat("id", { numeric: "auto" });   // before
const rtf = new Intl.RelativeTimeFormat("en", { numeric: "auto" });   // after
```
Deleted: none.

## UI/UX Changes (Lo-Fi)

Same layouts; English labels. Landing H1: "Build worlds. Characters remember everything."

## Flowchart

```
login on kepler-ai-app.vercel.app → POST kepler-api …/auth/login
  → CORS allows origin (redeployed API) → token → /explore
```

## Verification Plan

- `grep -rniE "\b(yang|untuk|dengan|kamu|karakter|belum|simpan|masuk)\b" frontend/app frontend/components frontend/lib` returns nothing.
- `tsc`, `eslint`, `next build`.
- Browser at 390 px and desktop: landing, auth, explore, chats, chat, settings, editors.
- Production: preflight from `https://kepler-ai-app.vercel.app` gets
  `Access-Control-Allow-Origin`.
