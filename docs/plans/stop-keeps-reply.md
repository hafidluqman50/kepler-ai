# Stop Keeps the Reply

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done 2026-12-22 |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan: pressing Stop keeps the text written so far |
| 1.1 | 2026-12-22 | Self-review. Definition of Done: a turn is saved once, whoever is first, because Vercel documents disconnect detection for Node only and a Go server may keep writing after Stop. A user message without an answer gets a button to ask for one |
| 1.2 | 2026-12-22 | Header: done. Code Shape: `Stop` returns the chat detail, like deleting a message does. Verification Plan: results |

## Problem Statement

1. Stop throws the half-written reply away: the browser closes the connection,
   the model call fails with "canceled", and `generate` returns before saving.
2. If the server does not notice the closed connection, it finishes and saves
   the full reply, so after a refresh there is text the user never saw.
3. After Stop, a user message can stay without an answer and nothing on screen
   asks for one.

## Definition of Done

- After Stop, the chat shows exactly the text that was on screen, saved, with
  the existing "Cut off" label and Continue button. Works for a new reply, for
  another version (kept as its own version) and for Continue.
- One turn is saved once. Every save checks, under the chat's row lock, that the
  last message is still the one the turn started from; the later save is
  dropped.
- When the connection is lost (tab closed, phone locked) and the server notices,
  it saves what it had in the same way.
- Stop before any text saves nothing.
- When the last message is the user's and nothing is being written, a
  "Get a reply" button is shown.

Known limit: Stop before the first word, on a server that does not notice the
closed connection, can still end in a full reply appearing later.

## Feature Description

The browser aborts the stream and sends the text it has to
`POST /chats/:id/stop`. The server stores it as the result of that turn.
`message_id` and `base` (the message's content before the turn) identify the
turn for another version and for Continue; for a new reply the last message
must be the user's. The user can already edit any reply, so accepting reply
text from the browser gives no new power.

## Impacted Files

- [NEW] `backend/src/service/chat/chat_turn_service.go`: saving the result of a turn, once. Reuse check: the save block of `chat_reply_service.go` moves here; `ChatStorageService` writes without a check.
- [NEW] `backend/src/http/request/chat/stop_request.go`.
- [MODIFY] `chat_reply_service.go`, `service/agent/reply_service.go`, `chat/index.go`, `handlers/chat/replies.go`, `routes/router.go`.
- [NEW] `backend/test/service/chat/chat_turn_service_live_test.go`.
- [MODIFY] `frontend/http/client.ts`, `frontend/app/chats/[id]/ChatRoom.tsx`.
- No migration.

## Code Shape

```go
// Before
result, err := agent.RunReply(ctx, run)
if err != nil { return model.ChatMessage{}, err }
// save by mode, unchecked

// After
result, err := agent.RunReply(ctx, run) // on a lost reader: Interrupted, with the text so far
if err != nil && !(result.Interrupted && result.Text != "") { return …, providerError(err) }
return service.Turns.Save(context.WithoutCancel(ctx), chat.ID, turn, result)
```

### New

```go
type Turn struct { Mode TurnMode; MessageID int64; Base string } // what the turn started from.
type ChatTurnService struct { Storage *ChatStorageService; Transactions *repository.Transactions }
func (service *ChatTurnService) Save(ctx, chatID string, turn Turn, result agent.ReplyResult) (model.ChatMessage, error)
func (service *ChatTurnService) Stop(ctx, userID int64, chatID string, input StopInput) (ChatDetail, error)
```

### Call flow (after)

```
Stop → abort stream → POST /stop → ChatTurnService.Stop → Save (locked, checked)
model finishes later → ChatTurnService.Save → the turn changed → dropped
```

### Deleted

`genMode` (becomes `TurnMode`).

## UI/UX Changes (Lo-Fi)

```
Ava
*She raises her sw            [Cut off] [Continue]

                      Draw your sword.
                      [ Get a reply ]
```

## Flowchart

```mermaid
flowchart TD
    A[Stop] --> B{Any text on screen?}
    B -- no --> C[Nothing saved]
    B -- yes --> D[Browser sends the text]
    D --> E{Last message still the one the turn started from?}
    E -- yes --> F[Save as cut off]
    E -- no --> G[Already saved, show it]
```

## Verification Plan

- Live tests: each mode saves the partial text once; a late full save is
  dropped; Stop after a finished reply changes nothing; another user gets 404;
  a canceled context saves the partial text.
- Go tests, `tsc`, `eslint`, `prettier`, `next build`.
- Playwright: Stop in the middle, reload, same text, Continue works.

Results, 2026-12-22: all Go tests pass, live ones included; frontend checks and
build pass; Playwright at 390 and 1440 px: the stopped text is identical after a
reload. Not verified: whether Vercel tells the Go server about the closed
connection. The result on screen does not depend on it.
