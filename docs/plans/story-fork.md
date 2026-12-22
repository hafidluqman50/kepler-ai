# Story Fork

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done 2026-12-22 |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan: a new chat that starts as a copy of this one up to a chosen message |
| 1.1 | 2026-12-22 | Self-review. Definition of Done: memory from after the fork point must not leak into the fork, copied messages cost no tokens, a shared photo survives deletion in one chat, Text me first starts Off. No migration: the origin is kept in the existing title |
| 1.2 | 2026-12-22 | Header: done. Code Shape: messages are copied one by one instead of `CreateMessages`, and a chapter border whose message was deleted maps to the nearest copied message. Verification Plan: results |

## Problem Statement

Trying another direction means rewinding, which deletes the old story. The
owner wants to branch: keep the original and play on from any earlier message.

## Definition of Done

- Every saved message has "Fork from here". A sheet explains it and asks once,
  because a chat cannot be deleted yet.
- The fork is a new chat with the same character, persona and settings, holding
  copies of all messages up to and including the chosen one, with their versions,
  photos and times. The original does not change. The fork opens right away.
- **No future in the fork.** Chapters that reach past the chosen message are left
  out and their messages are sent in full again. The story so far is left out
  when it covers later messages. Automatic facts are left out when anything after
  the chosen message was already summarized; facts written by the user stay.
- Token totals of the fork start at zero.
- "Text me first" starts Off in the fork, so one story does not write twice.
- Deleting a message with a photo keeps the stored file while another message of
  the user still shows it.
- Lists show where a fork came from ("Fork at message 12").

## Feature Description

`POST /chats/:id/fork` with `message_id` copies everything in one transaction.
Message ids are new, so chapter ranges and `compacted_until` are translated
from old ids to new ids.

## Impacted Files

- [NEW] `backend/src/service/chat/chat_fork_service.go`. Reuse check: `ChatService.Start` creates an empty chat with a greeting, nothing copies one.
- [NEW] `backend/src/http/request/chat/fork_request.go`.
- [MODIFY] `chat_repository.go`: `ImageInUse`.
- [MODIFY] `chat_message_service.go`: skip photos still in use.
- [MODIFY] `chat/index.go`, `handlers/chat/chats.go`, `routes/router.go`.
- [NEW] `backend/test/service/chat/chat_fork_service_live_test.go`.
- [NEW] `frontend/components/chat/ForkSheet.tsx`. Reuse check: `DeleteMessageSheet` has two actions and deletion texts.
- [MODIFY] `ChatRoom.tsx`, `ChatRow.tsx`, `ChatCard.tsx`, `http/client.ts`.
- No migration.

## Code Shape

### New

```go
type ChatForkService struct { Chats *repository.ChatRepository; Storage *ChatStorageService; Transactions *repository.Transactions }
func (service *ChatForkService) Fork(ctx, userID int64, chatID string, messageID int64) (model.Chat, error)
func forkMemory(chat model.Chat, entries []model.MemoryEntry, messageID int64) (story string, kept []model.MemoryEntry, coveredUntil int64) // drops what knows the future.

func (repository *ChatRepository) ImageInUse(ctx, userID int64, imageURL string) (bool, error)
```

### Before / After

```go
// Before: deleteImages deletes every upload of a deleted message
// After:  if used, err := service.Messages.ImageInUse(ctx, userID, imageURL); err != nil || used { continue }
```

### Call flow (after)

```
POST /fork → ChatForkService.Fork
└─ Transactions.Run: LockChat → Messages, Memories → forkMemory → Create chat → AddMessage for each → CreateMemories → UpdateCompaction
```

### Deleted

Nothing.

## UI/UX Changes (Lo-Fi)

```
[edit] [copy] [fork] [delete]

Fork the story
A new chat starts here with the 12 messages up to this one.
This chat stays as it is.
[ Fork from here ]  [ Cancel ]
```

## Flowchart

```mermaid
flowchart TD
    A[Fork from here] --> B[Copy messages up to it]
    B --> C{Memory reaches past it?}
    C -- no --> D[Copy memory]
    C -- yes --> E[Copy only what ends before it]
    D --> F[Open the new chat]
    E --> F
```

## Verification Plan

- Live tests: messages, versions and settings copied, original unchanged, totals
  zero, nudge off; fork before, inside and after a chapter; a merged story from
  later messages is dropped; another user's chat and message are 404; a shared
  photo is deleted only with its last message.
- Playwright at 390 and 1440 px: fork, new chat opens, original intact, label.

Results, 2026-12-22: all Go tests pass, live ones included; frontend checks and
build pass; Playwright at 390 and 1440 px passes.
