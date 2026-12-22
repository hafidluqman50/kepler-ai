# Story Text Colours

| | |
|---|---|
| **Version** | 2.1 |
| **Status** | Done |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan from the owner's report: replies are hard to read because dialogue and narration share one colour and run together in long paragraphs |
| 1.1 | 2026-12-22 | Status: Done. Verification Plan: results recorded |
| 2.0 | 2026-12-22 | Approach replaced at the owner's request: colour follows the Markdown shape (plain, italic, bold), with no detection of speech. Every section rewritten; `frontend/lib/dialogue.ts` and the automatic line breaks removed. Reason: models write speech in different ways (a reply with `— Aku menyukainya.` got no colour in 1.1), and a fixed rule is predictable |
| 2.1 | 2026-12-22 | Status: Done. Verification Plan: results recorded |

## Problem Statement

Plain, italic and bold text in a reply are all near-white, so narration and
speech run together. Version 1.1 guessed speech from quote marks and missed
replies that do not use them.

## Definition of Done

- In chat messages (replies, streaming text, user bubbles) and greetings:
  - plain text: the normal text colour (`--ink`);
  - `*italic*`: grey (`--ink-muted`), italic;
  - `**bold**`: gold (`--aura-gold`), medium weight; `***both***` is gold italic.
- Nothing else changes a colour: quote marks, dashes and position are ignored,
  and no line breaks are added.
- Display only: stored text, Copy, editing and the prompt are unchanged.
- Character page descriptions keep their current look.
- Contrast of each colour on the canvas and on user bubbles is at least 4.5:1.

## Feature Description

One CSS variant of the `Markdown` component.

## Impacted Files

- [DELETE] `frontend/lib/dialogue.ts`.
- [MODIFY] `frontend/components/character/Markdown.tsx`: the `story` variant colours `em` and `strong`; no rehype plugin.

## Code Shape

```tsx
// Before
story: '[&_.dialogue]:text-aura-gold … [&_.dialogue-break]:h-3'   + rehypeDialogue
// After
story: 'text-ink [&_em]:text-ink-muted [&_strong]:font-medium [&_strong]:text-aura-gold'
```

Call flow: `ReactMarkdown` → remark-gfm → HTML. Deleted: `rehypeDialogue` and its helpers.

## UI/UX Changes (Lo-Fi)

```
*Ia melirik ke arah Luqman…*   — Aku menyukainya.   **"Tunggu!"**
 grey italic                    white                gold
```

## Flowchart

```mermaid
flowchart LR
    A[Markdown] --> B[plain: white]
    A --> C[italic: grey]
    A --> D[bold: gold]
```

## Verification Plan

- Playwright: computed colours of plain, italic, bold and bold-italic text in
  replies and user bubbles; screenshots at 1440 and 390 px; contrast computed.
- `tsc`, `eslint`, `prettier`, `next build`.

### Results (2.1)

- Computed colours at 1440 and 390 px: plain `--ink`, italic `--ink-muted`, bold and bold-italic `--aura-gold`, in replies and user bubbles; no page errors.
- Contrast on canvas / bubble: plain 17.3 / 13.9, italic 7.5 / 6.1, bold 8.5 / 6.8.
- `tsc`, `eslint`, `prettier` and `next build` pass.
