# Chat Drawers

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Done |
| **Date Created** | 2026-12-23 |
| **Last Updated** | 2026-12-23 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-23 | Initial plan, from the owner's request to use shadcn's Drawer for the chat panels because it suits touch better |
| 1.1 | 2026-12-23 | Status: Done. Verification Plan: results recorded |

## Problem Statement

The six bottom panels of a chat (settings, chat list, token usage, delete
message, delete chat, fork) are hand-written `div`s. They cannot be dragged
away, do not keep focus inside, open without motion, and each repeats the same
overlay, header, Escape and close code. The design shows a grab handle the app
does not have.

## Definition of Done

- All six use shadcn's Drawer (`vaul` on Radix Dialog) with a grab handle.
- Dragging down, tapping outside, Escape and the close button all close it with
  the same motion.
- Panels that scroll or hold sliders and text fields are dragged by their
  header only, so scrolling and sliders never move the panel.
- Texts, actions and sizes stay as they are, at 390 and 1440 px.

## Feature Description

`components/ui/drawer.tsx` is shadcn's component on Kepler's tokens.
`ChatDrawer` adds what the six panels share: title, close button, the scrolling
or fixed body, and calling `onClose` after the closing motion.

## Impacted Files

- [NEW] `frontend/components/ui/drawer.tsx`. Reuse check: `components/ui/` has
  no dialog or sheet.
- [NEW] `frontend/components/chat/ChatDrawer.tsx`. Reuse check: the shared part
  exists only as six copies.
- [MODIFY] `ChatSettingsSheet`, `ChatListSheet`, `ContextUsage`,
  `DeleteMessageSheet`, `DeleteChatSheet`, `ForkSheet`.
- [MODIFY] `frontend/package.json`: `vaul`.

## Code Shape

Before (each panel):

```tsx
useEffect(() => { /* Escape → onClose */ }, [onClose]);
<div className="fixed inset-0 z-40"><button onClick={onClose} /><section role="dialog">…</section></div>
```

After:

```tsx
interface ChatDrawerProps { title: string; onClose: () => void; dragByHeader?: boolean; children: ReactNode }
<ChatDrawer title="Delete chat" onClose={onClose}>…</ChatDrawer>
```

Call flow: drag, overlay, Escape or `DrawerClose` → `open = false` → motion →
`onAnimationEnd` → `onClose` → the caller unmounts it.

Deleted: the overlay, header and Escape effect in each panel.

## UI/UX Changes (Lo-Fi)

```
┌──────────────────────┐
│         ────         │ ← drag here
│ Chat settings     ✕  │
│ [Generation][Memory] │
│ …scrolls…            │
│ [        Save       ]│
└──────────────────────┘
```

## Flowchart

```
open ─► slides up ─► drag down past a quarter / tap outside / Esc / ✕ ─► slides down ─► unmounted
                  └► smaller drag ─► springs back
```

## Verification Plan

- `tsc`, `eslint`, `prettier`, `next build`.
- Playwright with touch at 390 px and a mouse at 1440 px: open each panel, drag
  it away, a small drag springs back, a slider drag keeps it open, Escape,
  outside tap, focus stays inside, save works, delete from the chat list works.

### Results (1.1)

Playwright, touch at 390 px and mouse at 1440 px, no page or console errors.
For all six panels: a 25 px drag springs back; a long drag, Escape, an outside
tap and the close button close it. Dragging a slider or the settings body does
not move the panel, focus stays inside, saving works and closes it, the
composer can be typed in afterwards, and deleting from the chat list keeps the
list open. Not tested on a real iPhone or Android device. `npm ci` works from
the new lockfile.
