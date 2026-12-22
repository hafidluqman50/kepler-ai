# Story Text: Dialogue and Narration

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Done |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan from the owner's report: replies are hard to read because dialogue and narration share one colour and run together in long paragraphs |
| 1.1 | 2026-12-22 | Status: Done. Verification Plan: results recorded |

## Problem Statement

1. Narration (italics) and dialogue (often bold) are both near-white, so a
   long reply is one block where speech is hard to pick out.
2. Models put several lines of dialogue and narration in one paragraph.
3. Models format differently: `**"speech"**`, plain `"speech"`, or speech
   inside italics. Styling by bold alone would miss most of them.

## Definition of Done

- In chat messages (replies, streaming text, user bubbles) and greetings:
  - text inside `"…"` or `“…”` is **dialogue**: gold, medium weight, upright;
  - everything else is **narration**: soft grey, italic where the model wrote italics;
  - bold that is not dialogue stays bright and bold, so emphasis still shows.
- Dialogue that follows a finished sentence in the same paragraph starts on
  its own line with a small gap. A tag after dialogue (`… she says.`) and
  dialogue introduced by a comma (`She says, "…"`) stay on the line.
- An unclosed quote (streaming, or speech continued in the next paragraph)
  colours to the end of that paragraph only. Quotes inside code are ignored.
- Stored text, Copy, editing and the prompt are unchanged; this is display only.
- Character page descriptions keep their current look.
- Contrast of both colours on the canvas and on user bubbles is at least 4.5:1.

## Feature Description

A rehype plugin walks each paragraph in reading order, toggles at quote
marks, and wraps speech in `<span class="dialogue">`. Colours come from
existing tokens (`--aura-gold`, `--ink-soft`).

## Impacted Files

- [NEW] `docs/plans/story-text.md`: this plan.
- [NEW] `frontend/lib/dialogue.ts`: the rehype plugin.
  - Reuse check: `Markdown.tsx` has no plugins of its own and no existing
    helper splits text by quotes.
- [MODIFY] `frontend/components/character/Markdown.tsx`: `variant` (`page` default, `story`).
- [MODIFY] `frontend/app/globals.css`: `--color-aura-gold` in the theme.
- [MODIFY] `ChatRoom.tsx`, `CharacterProfile.tsx`, `CharacterEditor.tsx`: `variant="story"` on messages and greetings.

## Code Shape

```ts
const rehypeDialogue = () => (tree: Root) => void   // wraps speech per paragraph; pure
```

```tsx
// Before
const Markdown = ({ children }: { children: string }) => …
// After
interface MarkdownProps { children: string; variant?: 'page' | 'story' }
```

Call flow: `ReactMarkdown` → remark-gfm → `rehypeDialogue` (story only) → HTML. Deleted: nothing.

## UI/UX Changes (Lo-Fi)

```
Talia menegakkan punggungnya perlahan…            (grey italic)

"Jika analisismu tepat, … senat," ucap Talia …    (gold, then grey italic)

"Maka kata maafmu sama sekali tidak berguna…"     (gold)
```

## Flowchart

```mermaid
flowchart LR
    A[Paragraph text in order] --> B{Quote mark?}
    B -- opens --> C{After a finished sentence?}
    C -- yes --> D[New line, then dialogue]
    C -- no --> E[Dialogue on the same line]
    B -- closes --> F[Back to narration]
```

## Verification Plan

- Playwright on a chat with bold speech, plain speech, speech in italics,
  curly quotes, speech across bold and italics, an unclosed quote, code, a
  list, and an apostrophe: the text of `.dialogue` spans and the breaks match;
  visible text equals the source text; contrast computed; 390 and 1440 px.
- `tsc`, `eslint`, `prettier`, `next build`.

### Results (1.1)

- Playwright 1440 / 390: every case in the plan marked as expected (speech split by italics gives adjacent spans that read as one line); the apostrophe, bold emphasis and code were left alone; no page errors.
- Contrast: gold 8.5 on the canvas and 6.8 on bubbles; grey 10.7 and 8.6.
- `tsc`, `eslint`, `prettier` and `next build` pass.
