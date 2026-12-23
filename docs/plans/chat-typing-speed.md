# Chat Typing Speed and Enter Key

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done |
| **Date Created** | 2026-12-23 |
| **Last Updated** | 2026-12-23 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-23 | Initial plan, from the owner's report that typing gets slower as a chat grows |
| 1.1 | 2026-12-23 | Status: Done. Verification Plan: results recorded |
| 1.2 | 2026-12-23 | Owner report: Enter on a phone sent the message. Title, Problem Statement, Definition of Done, Code Shape and Results: Enter adds a new line on touch devices and the box grows with the text |

## Problem Statement

The composer's text is state of `ChatRoom`, the component that also renders
every message. Each typed letter renders the whole list again and parses the
Markdown of every message again. Each streamed piece of a reply does the same.
Time from key press to paint (local, 390 px, CPU slowed 4×, median):

| Messages | Before |
|---|---|
| 11 | 51 ms |
| 45 | 206 ms |
| 201 | 865 ms |

Effects are not the cause: none of them runs when the draft changes.

On a phone the keyboard has no Shift+Enter, so Enter sent the message and a
second line could not be written.

## Definition of Done

- On a device whose main pointer is touch, Enter adds a line and only the send
  button sends. With a mouse or trackpad, Enter sends and Shift+Enter adds a
  line. Enter never sends while the keyboard is still composing a word.
- The box grows with its lines up to its existing maximum height.

- Typing does not render the message list; the delay does not grow with the
  number of messages.
- While a reply streams, only the message being written parses its Markdown.
- Sending, Shift+Enter, attach, paste, drop, remove, failed upload keeping the
  text, Stop, persona, Think, Web and reply length behave as before.

## Feature Description

- `Composer` owns the draft, the picked images and the upload. `ChatRoom` gets
  the finished message through `onSend(text, urls)`.
- `Markdown` is memoized: its props are strings, so an unchanged message is
  skipped.

## Impacted Files

- [NEW] `frontend/components/chat/Composer.tsx`.
  - Reuse check: `MessageEditor.tsx` edits a saved message (Save, Regenerate,
    summary note) and has no images, persona or reply options.
- [MODIFY] `frontend/app/chats/[id]/ChatRoom.tsx`: loses the draft, image and
  web-key state and the form.
- [MODIFY] `frontend/components/character/Markdown.tsx`: `memo`.

## Code Shape

Before:

```tsx
// ChatRoom
const [draft, setDraft] = useState('');
const [picked, setPicked] = useState<PickedImage[]>([]);
async function submit(event?: React.FormEvent) { /* upload, then run('send', …) */ }
// <form onSubmit={submit}> … <textarea value={draft} … />
```

After:

```tsx
interface ComposerProps {
    chat: Chat | null;
    characterName: string;
    personas: Persona[];
    busy: boolean;
    onSend: (text: string, images: string[]) => void;
    onStop: () => void;
    onPatch: (changes: Partial<Chat>) => void;
    onError: (message: string | null) => void;
}
const Composer = (props: ComposerProps) => { /* draft, picked, uploading, submit */ };

const Markdown = memo(({ children, variant = 'page' }: MarkdownProps) => { /* unchanged */ });
```

Call flow: key press → `Composer` renders → nothing else.
Enter → `Composer.submit` → upload images → `onSend` → `ChatRoom.run('send')`.

```tsx
const isTouch = () => window.matchMedia('(pointer: coarse)').matches;
// onKeyDown: before `event.key === 'Enter' && !event.shiftKey`
// after      `… && !event.nativeEvent.isComposing && !isTouch()`
```

Deleted from `ChatRoom`: `draft`, `picked`, `uploading`, `hasSearchKey`,
`fileInput`, `pickedRef`, `pick`, `unpick`, `submit`.

## UI/UX Changes (Lo-Fi)

None. The composer looks the same.

## Flowchart

```
key ──► Composer state ──► textarea
Enter ─► Composer.submit ─► onSend ─► ChatRoom.run ─► messages
```

## Verification Plan

- `tsc`, `eslint`, `prettier`, `next build`.
- Playwright: the same measurement at 11, 45 and 201 messages.
- Playwright at 390 and 1440 px: send, attach and drop an image, Stop.

### Results (1.1)

| Messages | Before | After |
|---|---|---|
| 11 | 51 ms | 17 ms |
| 45 | 206 ms | 16 ms |
| 201 | 865 ms | 21 ms |

- 390 and 1440 px, no page errors: Shift+Enter, send, Stop, reply length,
  Think, drop, paste, the four-image limit, file type errors, and upload only
  on send all behave as before.
- `tsc`, `eslint`, `prettier` and `next build` pass.

### Results (1.2)

- Playwright, phone profile (touch): Enter adds a line and sends nothing, the
  box grows from 44 to 92 px, the send button sends, the box shrinks again.
- Playwright, 1440 px with a mouse: Enter sends, Shift+Enter adds a line.
