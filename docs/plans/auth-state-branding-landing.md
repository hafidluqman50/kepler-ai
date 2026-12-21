# Auth State, Branding and Landing Page

| | |
|---|---|
| **Version** | 1.3 |
| **Status** | Done |
| **Date Created** | 2026-12-20 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-20 | Initial plan: one session hook, sign-up onboarding to home, logout, stale-token cleanup; app icon, favicon and OG image; landing rewritten around real differentiators |
| 1.1 | 2026-12-20 | Header: status set to Done after the production deploy (commit 18d36a9) and local end-to-end checks passed. |
| 1.2 | 2026-12-21 | Definition of Done (bug fix): the hero's `.aura::before` glow extends 10% above the section and was catching clicks over the header, so Sign in and Start free could not be clicked. The glow gets `pointer-events: none` and the landing header sits above it (`relative z-20`) |
| 1.3 | 2026-12-21 | Definition of Done (bug fix): the landing header's Sign in link was hidden below 640 px, leaving phones no way to sign in from the landing; it now shows at every width |

## Problem Statement

- Every page read the token on its own. The landing page always showed
  "Mulai" even when signed in; login and sign-up stayed reachable while
  signed in; an expired token was never cleared; there was no sign-out.
- After sign-up the user landed on the persona page and stayed there after
  saving, instead of reaching the home feed.
- The app used the default Next.js favicon; no app icon or link preview image.
- The landing page described generic features and did not say why Kepler is
  different.

## Definition of Done

- `lib/session.ts` `useSession()` returns `loading | guest | user` for every
  page, reacts to sign-in/out in this tab and others, and caches `/me` per token.
- A 401 on any authenticated call clears the token (`http/client.ts`).
- Login and sign-up redirect to `/explore` when already signed in.
- Sign-up goes to `/personas?welcome=1`; saving the persona (or "Lewati")
  goes to `/explore`. Login goes to `/explore`.
- Profile has a sign-out button.
- `app/icon.svg`, `app/favicon.ico`, `app/apple-icon.png`,
  `app/opengraph-image.png`, `app/twitter-image.png`; site metadata with
  `metadataBase`. The wordmark and README logo use the same orbit mark.
- Landing: auth-aware header and calls to action; sections for the three
  differentiators (bring your own model, lorebook + scripts, prompt
  preview), three steps, features, creators, FAQ. No invented numbers or
  testimonials.
- Chat settings tabs no longer clip (tab list does not shrink).

## Impacted Files

- `[NEW] frontend/lib/session.ts` — reuse check: auth lived only in
  `http/client.ts` `token`; no shared hook existed.
- `[NEW] frontend/components/landing/AuthAware.tsx` — the landing page is a
  server component; only these buttons need the session.
- `frontend/http/client.ts`, `frontend/components/layout/AuthForm.tsx`,
  `frontend/app/personas/page.tsx`, `frontend/app/page.tsx`,
  `frontend/app/layout.tsx`, `frontend/components/layout/Wordmark.tsx`,
  `frontend/components/ui/tabs.tsx`, `frontend/public/logo.svg`,
  `[NEW] frontend/app/{icon.svg,apple-icon.png,opengraph-image.png,twitter-image.png}`.

## Code Shape

```ts
// lib/session.ts
export function useToken(): string | null | undefined   // undefined during SSR
export function useSession(): { status: "loading" | "guest" | "user"; user: User | null }
export function rememberUser(token: string, user: User): void
export function signOut(): void

// http/client.ts — token.set dispatches AUTH_EVENT; request() on 401 (non-/auth) → token.set(null)
```

## Verification Plan

- Browser: sign up → persona onboarding → save → `/explore`; landing shows
  "Buka Kepler" when signed in; `/login` while signed in → `/explore`;
  sign out → landing shows "Mulai gratis".
- Favicon and OG image served by the build.
