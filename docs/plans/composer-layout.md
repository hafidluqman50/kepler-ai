# Composer Layout

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done |
| **Date Created** | 2026-12-23 |
| **Last Updated** | 2026-12-23 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-23 | Initial plan, from the owner's report that the composer does not match the design |
| 1.1 | 2026-12-23 | Status: Done. Verification Plan: results recorded |
| 1.2 | 2026-12-23 | Definition of Done: a chat without a persona says "As you" instead of the first persona; the suggestion chips are now in scene-status 1.4 |

## Problem Statement

The design has an action button (`*`), the text box and the send button in one
row, and the persona with its initial and the reply length with an icon below.
The app puts everything in one card, without the action button, the initial or
the icons. Typing `*` for an action is slow on a phone keyboard.

## Definition of Done

- Row 1: `*`, text box, Send (Stop while a reply is written).
- Row 2: persona with initial and arrow; Think, Web, attach; reply length with
  its icon at the right end. Think, Web and attach are not in the design and stay.
- `*` wraps the selected text in asterisks, or inserts `**` with the cursor
  between them, and keeps the keyboard open.
- Everything fits at 360 px without overlap. Sending, Enter, paste, drop,
  images and Stop behave as before.
- A chat without a persona shows "As you".
- Not included: the suggestion chips. They need text written by the model, so
  they need a decision about cost.

## Impacted Files

- [MODIFY] `frontend/components/chat/Composer.tsx`. No new files.

## Code Shape

Before: `<form><div card>{images}<textarea/><row>persona … send</row></div></form>`

After:

```tsx
function insertAction() // wraps the selection of the text box in asterisks
<form>
    {images}
    <row><Button *> <textarea/> <Button send|stop></row>
    <row>persona · Think · Web · attach …… length</row>
</form>
```

Deleted: the card around the text box.

## UI/UX Changes (Lo-Fi)

```
( * ) [ Reply to Mira…            ] ( ↑ )
[(L) As Luqman ▾] 💡 🌐 📎      ≡ Medium
```

## Flowchart

```
* ─► text selected? ─yes─► *text*
                     └no─► *|*   (cursor between)
```

## Verification Plan

`tsc`, `eslint`, `prettier`, `next build`; Playwright at 360, 390 and 1440 px:
overlap, `*` with and without a selection, send, Enter on phone and desktop,
image drop, Stop.

### Results (1.1)

All checks pass at 360, 390 and 1440 px: nothing overlaps, `*` wraps a
selection or puts the cursor between two asterisks, and send, Enter, paste,
drop, images, Stop, Think and reply length behave as before.
