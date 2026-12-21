# Message Edit

| | |
|---|---|
| **Version** | 1.3 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: edit any user message or character reply in place; Save and regenerate for the latest user message; summarized messages point to their chapter |
| 1.1 | 2026-12-21 | Review fixes. Impacted Files: added `memory_compactor.go` (`MemoryView.FromID`/`ToID`, `MemoryState.CoveredUntil`), removed the no-op `ChatSettingsSheet.tsx` row. Definition of Done: a covered message whose chapter was deleted shows the note without a range |
| 1.2 | 2026-12-21 | Status: Approved by the owner |
| 1.3 | 2026-12-21 | Done. Feature Description: a just-sent user message still has a temporary id in the web app, so saving it first reloads the chat to get the real id; Ctrl/Cmd+Enter saves and Escape cancels. Verification Plan: results recorded |

## Problem Statement

The owner asked for editing, as in Janitor:

1. A character reply cannot be edited. When the model gets a detail wrong
   (a name, a fact, a line the user does not want), the only options are a
   new version or living with it, and the wrong text keeps steering later
   replies because it stays in history.
2. A user message cannot be edited. A typo or a change of mind means sending
   a correction as a new message.
3. Actions (copy, versions, continue) exist only on the newest reply.

## Definition of Done

- **Edit any message** in the chat, user or character, by its owner:
  - A pencil button on every message opens the text in place (a textarea at
    the message's width) with **Cancel** and **Save**.
  - Save stores the new text. Empty text is refused unless the message has
    images (a user message may keep only its images).
  - A character reply's edit changes **the selected version only**; other
    versions (swipes) keep their text. The edited text is what the model reads
    from then on, in history and in compaction.
  - Images, reasoning, tool cards and token usage are kept. A reply marked
    *Cut off* keeps the mark, so Continue still works on it.
- **Save and regenerate**: on the latest user message (the one the newest
  reply answers, or the last message when there is no reply after it), the
  editor shows a second button that saves and then writes a new version of
  the reply below it, exactly like "Write another version". When the user
  message is the very last message (the reply failed), it sends a reply
  instead.
- **Summarized messages** (covered by a chapter): editing works, and the
  editor says "This message is already summarized in Messages 1–20. Edit that
  chapter in Chat memory to change what the AI remembers." with a link that
  opens the Memory tab (through the existing `initialTab="mem"`). The chapter
  is not rewritten automatically. A covered message whose chapter the user
  deleted shows "This message is already summarized." without a range.
- **Older replies** get a small action row with Edit and Copy (versions and
  Continue stay on the newest reply only). User messages get Edit under the
  bubble.
- While a reply is streaming, editing is disabled.
- Length limit: 16,000 characters, the same order as a long message; longer
  text is refused with `chat: message is too long`.
- API: `PATCH /chats/:id/messages/:mid` with `{ "content": "…" }`, returns the
  updated message. Only the chat's owner; a message of another chat is 404.

## Feature Description

`ChatService.EditMessage` loads the chat (`owned`), the message (by id and
chat id), validates the text, and writes it. For an assistant message it sets
the content of the selected swipe and of the message (`Current` /
`SetCurrent`), so the version list stays consistent; for a user message it
sets `content`. It reuses `updateMessage` (which already writes `content`,
`swipes`, `swipe_index`, `tools`, `usage`, …).

Save and regenerate is two existing calls from the web app: `editMessage`,
then `regenerate` (or `send` with empty content when the edited message is the
last one). No new streaming path.

No migration: the columns exist.

## Impacted Files

- [NEW] `docs/plans/message-edit.md`: this plan.
- [MODIFY] `backend/src/service/chat/chat_service.go`: `EditMessage`, `MaxMessageRunes`.
- [MODIFY] `backend/src/repository/chat_repository.go`: `FindMessage(ctx, chatID, messageID)`.
  - Reuse check: `LastMessage` only returns the newest; `Messages` loads the
    whole chat. A single-row lookup by id and chat id is the narrow query.
- [MODIFY] `backend/src/http/handlers/chat/handler.go`, `backend/src/http/routes/router.go`: `EditMessage`, `PATCH /chats/:id/messages/:mid`.
- [NEW] `backend/test/service/chat/message_edit_live_test.go`: database test.
- [MODIFY] `frontend/http/client.ts`: `editMessage`.
- [NEW] `frontend/components/chat/MessageEditor.tsx`: textarea, Cancel, Save, Save and regenerate, the summarized note.
  - Reuse check: the composer (`ChatRoom`) owns sending, images and the Web
    pill; an in-place editor shares none of that, so it is its own component.
- [MODIFY] `frontend/app/chats/[id]/ChatRoom.tsx`: edit state, pencil buttons, older-reply action row, Save and regenerate.
- [MODIFY] `backend/src/service/chat/memory_compactor.go`: `MemoryView.FromID`, `ToID`; `MemoryState.CoveredUntil`.
- [MODIFY] `frontend/http/types.ts`: `MemoryEntry.from_id`, `to_id`; `MemoryState.covered_until`.
- [MODIFY] `README.md` (Chat feature line, API table).

## Code Shape

### New

```go
const MaxMessageRunes = 16000

func (service *ChatService) EditMessage(ctx context.Context, userID int64, chatID string, messageID int64, content string) (model.ChatMessage, error) {
    chat, err := service.owned(ctx, userID, chatID)
    // ...
    message, ok, err := service.Chats.FindMessage(ctx, chat.ID, messageID)
    // !ok → 404 "chat: message not found"
    content = strings.TrimSpace(content)
    // empty and no images → 400 "chat: message is empty"
    // > MaxMessageRunes → 400 "chat: message is too long"
    if message.Role == model.RoleAssistant {
        swipe := message.Current()
        swipe.Content = content
        message.SetCurrent(swipe)
    } else {
        message.Content = content
    }
    return message, service.updateMessage(ctx, &message)
}
```

```go
func (repository *ChatRepository) FindMessage(ctx context.Context, chatID string, messageID int64) (model.ChatMessage, bool, error) // one message of one chat.
func EditMessage(ginContext *gin.Context) // PATCH /chats/:id/messages/:mid; body {content}.
```

```ts
editMessage: (chatId: string, messageId: number, content: string) => request<ChatMessage>('PATCH', `/chats/${chatId}/messages/${messageId}`, { content })

interface MessageEditorProps {
    initial: string;
    summarizedIn?: string;          // chapter range when the message is covered
    allowEmpty: boolean;            // true when the message has images
    canRegenerate: boolean;         // the latest user message
    onCancel: () => void;
    onSave: (content: string, regenerate: boolean) => Promise<void>;
    onOpenMemory: () => void;
}
const MessageEditor = (props: MessageEditorProps) => …   // in-place editor for one message.
```

`MemoryEntry` already carries `range`; the web app needs a message's chapter,
so `MemoryState` gains `covered_until` (message id, `chats.compacted_until`)
and each chapter view gains `from_id` / `to_id`.

### Before / After

`MemoryView` (`memory_compactor.go`)

```go
// Before
type MemoryView struct { ID; Kind; Source; Content; Range }
// After
type MemoryView struct { ID; Kind; Source; Content; Range; FromID *int64 `json:"from_id,omitempty"`; ToID *int64 `json:"to_id,omitempty"` }
```

### Call flow (after)

```
Edit → Save:              PATCH /chats/:id/messages/:mid → EditMessage → updateMessage
Edit → Save & regenerate: PATCH … → POST /chats/:id/regenerate (stream)  (or POST /messages {content:""} when the edited message is last)
```

### Deleted

Nothing.

## UI/UX Changes (Lo-Fi)

User message, 390 px:

```
                         ┌──────────────────────┐
                         │ Halo Mira, apa kabar?│
                         └──────────────────────┘
                                            ✎
```

Editing it (latest user message):

```
┌──────────────────────────────────────────┐
│ Halo Mira, apa kabar hari ini?           │
└──────────────────────────────────────────┘
            [ Cancel ] [ Save ] [ Save & regenerate ]
```

Older character reply:

```
Mira
*tersenyum* Halo…
✎  ⧉
```

Summarized message being edited:

```
This message is already summarized in Messages 1–20. Edit that chapter in
Chat memory to change what the AI remembers.  [Open Chat memory]
```

## Flowchart

```mermaid
flowchart TD
    A[Tap pencil] --> B[Editor in place]
    B -- Cancel --> Z[Unchanged]
    B -- Save --> C[PATCH message]
    B -- Save & regenerate --> C
    C --> D{Valid?}
    D -- no --> E[Error under the editor]
    D -- yes --> F{Regenerate?}
    F -- no --> G[Message updated]
    F -- yes --> H{Edited message is last?}
    H -- yes --> I[Send reply]
    H -- no --> J[Write another version of the reply]
```

## Verification Plan

- `message_edit_live_test.go`: edit a user message; edit a reply changes only
  the selected swipe; empty refused, empty with images allowed; too long
  refused; another user's chat and another chat's message are 404; the edited
  text is what `Preview` sends.
- Go build, vet, all tests.
- Playwright 390 / 1280: edit an older reply and a user message; Save and
  regenerate creates version 2 of the reply; the summarized note opens Chat
  memory; edit is disabled while streaming.
- `tsc`, `eslint`, `prettier --check`, `next build`.

### Results (1.3)

- `message_edit_live_test.go` (4 tests) and every other Go test pass.
- Playwright 390 / 1280 (local API, fake provider): an old reply inside
  `Messages 1–20` showed the summarized note and saved; a message sent a
  moment earlier was edited and *Save & regenerate* sent the corrected text to
  the model and added version 2 of the reply; editing the newest reply changed
  only its selected version (version 1 kept); edits survive a reload; no page
  errors. Earlier tours still pass.
