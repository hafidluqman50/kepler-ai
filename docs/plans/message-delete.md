# Message Delete

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Done |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan from the owner's report: delete one message, or a message and everything after it, with chapters, token totals and uploaded images kept consistent |
| 1.1 | 2026-12-22 | Done. Code Shape: `deleteRows` and `messagesToDelete` split out of `DeleteMessages`, `containsEntries` guards the merge, `deleteImages` takes the user id and only touches that user's chat uploads. Verification Plan: results recorded |

## Problem Statement

1. A message cannot be deleted. A wrong turn in the story can only be edited
   or followed by more messages, and it stays in what the model reads.
2. Deleting interacts with three things that already exist: chapters written
   from the deleted messages, token totals summed from messages, and uploaded
   images in object storage.
3. Found while reading the code: `repairGreeting` (`greeting-versions.md`)
   replaces the only message of a chat when it is a reply without versions,
   even when its text matches no greeting. After a delete that leaves one
   model reply, or in an old chat whose greeting was edited, it would
   overwrite that text.

## Definition of Done

- Every message, user or character, has a trash button. It opens a sheet:
  - **Delete this message** removes only that message.
  - **Delete this and N after it** rewinds the chat to just before it. Hidden
    on the newest message.
  - **Cancel**, Escape and the backdrop close it. Nothing is deleted before
    one of the two buttons is pressed. There is no undo, and the sheet says so.
- Deleting a reply removes all its versions.
- **Chapters**
  - Rewind: every chapter that covers a deleted message is removed, and the
    messages it covered that still exist are sent in full again.
  - Single delete: the chapter stays, as with an edit. The sheet says the
    message is still part of that chapter and links to Chat memory.
  - Text already merged into Story so far, and facts, are not rewritten. The
    sheet says so when the deleted messages were summarized.
- A chapter's label counts the messages that still exist.
- A summary being written while its messages are deleted is discarded.
- **Token totals** do not go down: usage of deleted replies is kept, because
  the provider already billed it.
- **Images** uploaded with a deleted message are deleted from storage after
  the message is gone. A storage failure is logged and never blocks the delete.
- Deleting is disabled while a reply is streaming.
- Only the chat's owner can delete; a message of another chat is 404.
- `repairGreeting` changes a message only when its text matches a greeting.

## Feature Description

`DELETE /chats/:id/messages/:mid?following=true` calls
`ChatService.DeleteMessages`, which locks the chat, deletes the rows, updates
chapters and `compacted_until`, keeps the usage, and returns the new
`ChatDetail`. The web app replaces its state with it.

`compacted_until` after a rewind from message `m`:

- some chapters touch `m` or later: the first of them starts at `f`, so it
  becomes `f - 1`;
- otherwise it becomes `min(compacted_until, m - 1)`.

Usage of deleted versions is added to `chats.memory_usage` with `calls`
unchanged, so `summary_calls` stays right. No migration.

## Impacted Files

- [NEW] `docs/plans/message-delete.md`: this plan.
- [NEW] `backend/src/service/chat/message_delete.go`: `DeleteMessages` and its steps.
  - Reuse check: `chat_service.go` owns the reply turn and is already the
    largest file; deleting touches messages, memory and media, so it is its
    own stage file, like `memory_compactor.go`.
- [MODIFY] `backend/src/service/chat/memory_compactor.go`: `chapterRange` counts existing messages; `Compact` and `mergeIfNeeded` discard a result whose source was deleted.
- [MODIFY] `backend/src/service/chat/chat_service.go`: `MediaSource.Delete`; `repairGreeting` needs a match.
- [MODIFY] `backend/src/service/external/object_storage.go`: `Delete`.
- [MODIFY] `backend/src/repository/chat_repository.go`: `DeleteMessageRows`.
  - Reuse check: no method deletes messages today; `CountMessagesAfter`
    exists and is reused for the discard check.
- [MODIFY] `backend/src/http/handlers/chat/handler.go`, `backend/src/http/routes/router.go`.
- [NEW] `backend/test/service/chat/message_delete_live_test.go`; [MODIFY] `greeting_versions_live_test.go`, `own_images_test.go`, `backend/test/service/external/object_storage_test.go`.
- [NEW] `frontend/components/chat/DeleteMessageSheet.tsx`.
  - Reuse check: `components/ui` has no dialog; the other sheets
    (`ContextUsage`, `ChatListSheet`) hold their own content, so this follows
    their markup.
- [MODIFY] `frontend/app/chats/[id]/ChatRoom.tsx`, `frontend/http/client.ts`, `README.md`.

## Code Shape

### New

```go
func (service *ChatService) DeleteMessages(ctx context.Context, userID int64, chatID string, messageID int64, following bool) (ChatDetail, error) // the workflow.
func forgetChapters(chat *model.Chat, entries []model.MemoryEntry, fromID int64) []int64 // moves compacted_until back; returns chapter ids to delete.
func spentUsage(messages []model.ChatMessage) model.TokenUsage // usage of every version.
func (service *ChatService) deleteImages(ctx context.Context, messages []model.ChatMessage) // after commit, best effort.
func (repository *ChatRepository) DeleteMessageRows(ctx context.Context, chatID string, ids []int64) error
func (storage *ObjectStorage) Delete(ctx context.Context, objectURL string) error // only URLs inside the bucket.
```

### Before / After

```go
// Before
type MediaSource interface { PublicURL(key string) string }
func chapterRange(entry model.MemoryEntry, positions map[int64]int) string
// After
type MediaSource interface { PublicURL(key string) string; Delete(ctx context.Context, objectURL string) error }
func chapterRange(entry model.MemoryEntry, messages []model.ChatMessage) string
```

```ts
deleteMessage: (chatId: string, messageId: number, following: boolean) => request<ChatDetail>('DELETE', …)
interface DeleteMessageSheetProps { following: number; summarized: boolean; summarizedIn?: string; onDelete: (following: boolean) => Promise<void>; onOpenMemory: () => void; onClose: () => void }
```

### Call flow (after)

```
DELETE /chats/:id/messages/:mid
└─ DeleteMessages
   ├─ Transactions.Run: LockChat → Messages → DeleteMessageRows → forgetChapters → DeleteMemoryEntries → UpdateCompaction → Touch
   ├─ deleteImages (after commit)
   └─ Get → ChatDetail
```

### Deleted

`messagePositions` (replaced by counting inside `chapterRange`).

## UI/UX Changes (Lo-Fi)

Action rows: `✎ ⧉ 🗑` on replies, `✎ 🗑` under user messages. Sheet, 390 px:

```
Delete message                                  ×
This cannot be undone.
[ Delete this message                           ]
[ Delete this and 6 after it                    ]
[ Cancel                                        ]
```

## Flowchart

```mermaid
flowchart TD
    A[Trash button] --> B{Choice}
    B -- Cancel --> Z[Unchanged]
    B -- This message --> C[Delete one, chapters stay]
    B -- This and after --> D[Delete from here, drop chapters that cover them]
    C --> E[Keep usage in totals]
    D --> E
    E --> F[Delete uploaded images]
    F --> G[Room shows the new chat state]
```

## Verification Plan

- `message_delete_live_test.go`: single, rewind, chapter removal with
  `compacted_until` moved back, single delete inside a chapter, totals kept,
  images deleted, foreign chat and message refused, delete during a summary.
- `greeting_versions_live_test.go`: a lone reply that matches no greeting is untouched.
- `object_storage_test.go`: signed DELETE; a URL outside the bucket is refused.
- Go vet and all tests; `tsc`, `eslint`, `prettier`, `next build`; Playwright 390 / 1280.

### Results (1.1)

- All Go tests pass, including 7 delete tests on a local database, the lone-reply test and the signed DELETE test. Deleting a real object from Neon storage was not tested; the storage server in tests is a stand-in.
- Playwright 390 / 1280: one reply deleted, a message sent a moment earlier rewound with its reply, a rewind into a chapter removed the chapter, Escape deleted nothing, the result survived a reload, no page errors. The edit tour still passes.
