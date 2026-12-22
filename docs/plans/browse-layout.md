# Browse Layout: Explore and My Chats

| | |
|---|---|
| **Version** | 1.3 |
| **Status** | Done |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan from the owner's report: full-width Explore and My chats on desktop with side padding; chat cards no longer touch the screen edge on mobile |
| 1.1 | 2026-12-22 | Status: Done. Verification Plan: results recorded |
| 1.2 | 2026-12-22 | Scope: desktop navigation, approved by the owner (Problem Statement 4, Definition of Done, Impacted Files, Code Shape, UI/UX, Verification Plan) |
| 1.3 | 2026-12-22 | Status: Done. Verification Plan: desktop bar results recorded |

## Problem Statement

1. Explore is capped at 1024 px and My chats at 896 px. On a desktop the
   content sits in a narrow box with empty space on both sides.
2. On mobile the first chat card touches the screen edge. The strip has
   `px-4`, but `snap-start` aligns cards to the scroll container's edge because
   no scroll padding is set.
3. On desktop the chat strip and tag strip scroll sideways with a hidden
   scrollbar, so a mouse user cannot reach what is cut off.

4. From 768 px there is no navigation at all: `BottomNav` is `md:hidden` and
   nothing replaces it, so Profile, Settings and Scripts cannot be reached
   from Explore on a desktop.

## Definition of Done

- **Desktop navigation (≥ 768 px)**: a bar that stays at the top of Explore,
  My chats, Scripts (list and detail), Settings, Profile and the character
  page. Left: logo (to Explore), Explore, My chats, Scripts. Right: Create,
  Settings, Profile. The current section is highlighted and marked
  `aria-current`.
- A visitor who is not signed in sees the logo, Explore, Sign in and Start free.
- The chat room and the character and script editors keep their own headers.
- Buttons the bar repeats are hidden from 768 px: Create on Explore, the
  Scripts and Settings icons on Profile. Mobile is unchanged.

- Explore and My chats use the full width at every size, with side padding of
  20 px (mobile), 32 px (≥ 768), 48 px (≥ 1280) and 64 px (≥ 1536).
- The first card of every chat strip starts at the page padding, also after
  scrolling back, and lines up with the heading above it.
- Explore grid: 2 columns on mobile, then as many columns of at least 190 px
  as fit, with larger gaps.
- Explore header on desktop: title, search and Create share one row.
- From 1024 px the recent chats on Explore are a grid of 4 (6 from 1536 px)
  instead of a scrolling strip; "See all" opens the rest.
- From 768 px tags wrap to at most two rows; other tags stay reachable with
  `#tag` in search.
- My chats: character rows form 2 columns from 1024 px and 3 from 1536 px.
- Forms and reading pages (chat room, profile, settings, scripts, character)
  keep their narrow width. No horizontal page scroll at any size.

## Feature Description

Class changes only; no data or behaviour changes.

## Impacted Files

- [NEW] `docs/plans/browse-layout.md`: this plan.
- [MODIFY] `frontend/app/explore/page.tsx`: container, header row, strips, grid, skeleton.
- [MODIFY] `frontend/app/chats/page.tsx`: container, strip, character list, skeleton.
- [NEW] `frontend/components/layout/TopNav.tsx`: the desktop bar.
  - Reuse check: `BottomNav` is a fixed four-column tab bar with other items;
    `HeaderActions` belongs to the landing page and redirects signed-in users.
- [MODIFY] `frontend/app/{explore,chats,scripts,settings,personas}/page.tsx`, `CharacterProfile.tsx`, `ScriptDetail.tsx`: render `TopNav` above `main`.

## Code Shape

```tsx
// Before
<main className="mx-auto max-w-5xl px-4 pb-28">
<div className="no-scrollbar -mx-4 flex snap-x gap-3 overflow-x-auto px-4">
<ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
// After
<main className="px-5 pb-28 md:px-8 xl:px-12 2xl:px-16">
<div className="no-scrollbar -mx-5 flex snap-x scroll-px-5 gap-3 overflow-x-auto px-5 md:-mx-8 md:scroll-px-8 md:px-8 lg:mx-0 lg:grid lg:grid-cols-4 lg:overflow-visible lg:px-0 …">
<ul className={characterGridStyle}> // shared by the grid and its skeleton
```

```tsx
const TopNav = () => …            // usePathname + useSession; hidden below md
<><TopNav /><main>…</main></>     // in each page listed above
```

Call flow unchanged. Deleted: nothing.

## UI/UX Changes (Lo-Fi)

Desktop:

```
|<48>| Explore      [ search ........................ ]      [+ Create] |<48>|
|    | (Fantasy) (Drama) (Romance) …                                    |    |
|    | [chat] [chat] [chat] [chat]                              See all |    |
|    | [char] [char] [char] [char] [char] [char]                        |    |
```

Desktop bar:

```
◉ Kepler   Explore  My chats  Scripts            [+ Create]  Settings  (R) Profile
```

Mobile: cards start 20 px from the edge, the next card peeks in at the right.

## Flowchart

```mermaid
flowchart LR
    A[Width] -- under 768 --> B[2 columns, strips scroll, 20 px padding]
    A -- 768 to 1023 --> C[Fluid grid, chats scroll, 32 px]
    A -- 1024 and up --> D[Fluid grid, chats in a grid, 32 to 64 px]
```

## Verification Plan

- Playwright at 390, 768, 1024, 1440 and 1920 px: the left edge of the first
  chat card equals the heading's left edge, before and after scrolling the
  strip; no horizontal page scroll; screenshots reviewed.
- Playwright: every bar link from every page at 1440 px, signed in and signed
  out; hidden at 390 px; stays visible after scrolling.
- `tsc`, `eslint`, `prettier`, `next build`.

### Results (1.1)

- Playwright at 390 / 768 / 1024 / 1440 / 1920: heading and first chat card share the left edge (20 / 32 / 32 / 48 / 64 px) on both pages, before and after scrolling the strip; no horizontal page scroll; no page errors. Explore shows 2 / 3 / 4 / 6 / 8 columns.
- `tsc`, `eslint`, `prettier` and `next build` pass.

### Results (1.3)

- Playwright 1440: all six bar links opened from each of the six pages, the current section was marked, the bar stayed at the top after scrolling; signed out it shows Explore, Sign in and Start free. At 768 the bar fits on one line; at 390 only the bottom navigation shows. No horizontal scroll, no page errors.
