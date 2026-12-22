# Delete a Chat

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done 2026-12-22 |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan: delete a whole chat from its menu and from the lists |
| 1.1 | 2026-12-22 | Self-review. Definition of Done: photos shared with a fork stay, the menu item waits until a reply is finished. Code Shape: photo clean-up moves to its own service because two services need it |
| 1.2 | 2026-12-22 | Header: done. Definition of Done: the open chat has no bin in the chat list, its menu has one. Verification Plan: results |

## Problem Statement

A chat cannot be deleted. Forks and abandoned stories pile up in the lists.

## Definition of Done

- "Delete chat" in the chat menu and a bin on each row in My chats and in the
  chat list. A sheet names what is lost and asks once.
- The chat, its messages and its memory are deleted for good. Other chats, forks
  included, and the character stay.
- Uploaded photos are deleted from storage unless another message still shows them.
- From inside the chat, My chats opens afterwards; the browser's Back does not
  return to the deleted chat. In a list, the row disappears and the counts update.
- The menu item is disabled while a reply is being written.
- In the chat list opened from a chat, the open chat itself has no bin; its menu
  has the action.
- Another user's chat answers 404.

## Feature Description

`DELETE /chats/:id`. Messages and memory go with the chat through the existing
`ON DELETE CASCADE`.

## Impacted Files

- [MODIFY] `chat_service.go`: `Delete`. `chat_repository.go`: `DeleteOwned`.
- [MODIFY] `chat_image_service.go`: `ChatImageService.DeleteUnused`, moved from `chat_message_service.go`.
- [MODIFY] `chat/index.go`, `handlers/chat/chats.go`, `routes/router.go`.
- [NEW] `backend/test/service/chat/chat_delete_live_test.go`.
- [NEW] `frontend/components/chat/DeleteChatSheet.tsx`. Reuse check: `DeleteMessageSheet` is about one message and what follows it.
- [MODIFY] `ChatMenu.tsx`, `ChatRow.tsx`, `ChatListSheet.tsx`, `app/chats/page.tsx`, `ChatRoom.tsx`, `http/client.ts`.
- No migration.

## Code Shape

```go
// Before
func (service *ChatMessageService) deleteImages(ctx, userID int64, messages []model.ChatMessage)
// After
type ChatImageService struct { Chats *repository.ChatRepository; Media MediaSource }
func (service *ChatImageService) DeleteUnused(ctx, userID int64, messages []model.ChatMessage) // storage clean-up after rows are gone.
```

### New

```go
func (service *ChatService) Delete(ctx, userID int64, chatID string) error
func (repository *ChatRepository) DeleteOwned(ctx, userID int64, id string) (bool, error)
```

### Call flow (after)

```
DELETE /chats/:id → ChatService.Delete → Messages → DeleteOwned (cascade) → ChatImageService.DeleteUnused
```

### Deleted

`ChatMessageService.deleteImages`, `ChatMessageService.Media`.

## UI/UX Changes (Lo-Fi)

```
Delete chat
46 messages and this chat's memory are deleted for good. Forks stay.
[ Delete chat ]
[ Cancel ]
```

## Flowchart

```mermaid
flowchart TD
    A[Delete chat] --> B{Confirmed?}
    B -- no --> C[Nothing]
    B -- yes --> D[Delete chat, messages, memory]
    D --> E{Photo still used elsewhere?}
    E -- yes --> F[Keep the file]
    E -- no --> G[Delete the file]
```

## Verification Plan

- Live tests: rows gone, another chat untouched, another user 404, shared photo kept for the fork.
- Go tests, frontend checks, `next build`, Playwright at 390 and 1440 px.

Results, 2026-12-22: all Go tests pass, live ones included; frontend checks and
build pass; Playwright at 390 and 1440 px passes. Not verified: deleting a real
object in Neon storage.
