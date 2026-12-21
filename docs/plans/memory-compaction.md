# Memory Compaction

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Draft — waiting for owner approval |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: auto summary every 20 messages into chapters, chapters merged into a story so far, auto facts, all layers editable and used in the prompt; context size cap raised to 1,000,000 with a warning |
| 1.1 | 2026-12-21 | Review fixes. Feature Description: compaction reads each message's selected swipe, replaces images with `[image]`, and drops reasoning and tool cards; the `done` handler in `client.ts` passes `memory_due` to the room |

## Problem Statement

1. **Old messages vanish without a trace.** History that does not fit the
   chat's context size (default 32,000 tokens, about 100–150 roleplay
   messages) is dropped from the oldest end. Nothing summarizes it first, so
   early events are gone for the model.
2. **Long prompts are followed badly even when they fit.** Models attend most
   to the start and the end of a prompt; a long middle of raw history is where
   details get lost, and every reply resends all of it, which costs the user
   money and time.
3. **Chat memory is manual.** `chats.memory_summary` and `memory_entries`
   (facts) exist and enter the prompt, but only the user writes them.
4. The context size setting stops at 200,000; the owner wants to allow up to
   1,000,000 for models that support it.

## Definition of Done

- **Layers.** A chat's memory has three layers, all shown in Chat settings →
  Memory, all editable, all sent in the Memory section of the system message
  in this order:
  1. **Story so far** — `chats.memory_summary` (existing column).
  2. **Chapters** — one summary per compacted block of messages, oldest first,
     each labelled with its message range.
  3. **Facts** — short lasting facts (names, relationships, promises, injuries,
     items). Each is marked `auto` (written by compaction) or `user`.
- **Compaction.** The latest **20 messages are always sent in full**. When a
  chat has **40 or more messages not yet covered** by a chapter, the oldest
  20 of them become one chapter; messages covered by a chapter are no longer
  sent to the model. A chat therefore sends 20–39 raw messages plus memory.
- **Merge.** When there are more than **8 chapters**, or chapters together
  exceed **15 %** of the prompt budget, the oldest 4 chapters are merged into
  the story so far (the current story so far is part of the input, so user
  edits are kept) and removed.
- **Auto facts.** Each compaction may add up to 5 new facts (`auto`); a fact
  already present (case-insensitive) is not added again. User facts are never
  changed by compaction.
- **When it runs.** The `done` SSE event carries `memory_due: true` when
  compaction is due. The web app then calls `POST /chats/:id/memory/compact`,
  a separate request, so the reply is never slowed and the serverless function
  stays alive for the work. "Summarize now" in the Memory tab calls the same
  endpoint with `force: true` (compacts the oldest uncovered messages beyond
  the latest 20, any count ≥ 2).
- **Per chat toggle.** `Auto summary` (default on). Off: no `memory_due`, no
  automatic calls; Summarize now still works.
- **Model.** Compaction uses the chat's active proxy profile and model, not
  streamed, reasoning off, temperature 0.3, at most 900 output tokens. The
  summary is written in the language of the chat. A failure returns an English
  API error, is logged with chat id, changes nothing, and never affects
  replies. Two compactions of one chat never run at once (row lock).
- **Safety.** The compaction instruction describes format only, never a
  bypass of provider policies. Summaries are stored per chat and never shared
  with other users or chats.
- **Context size.** The setting accepts 2,000–1,000,000 tokens. Above 128,000
  the settings sheet shows: "Every reply resends up to this many tokens. Make
  sure your model supports it; large contexts cost more and are followed less
  closely." Default stays 32,000.
- Prompt preview shows the memory layers' tokens (`memory_story`,
  `memory_chapters`, `memory_facts`) and how many messages are covered.

## Feature Description

Compaction is a service step outside `Build` (which stays pure). It loads the
chat, its messages after `compacted_until`, the memory layers and the active
model; asks the model for JSON `{"chapter": "...", "facts": ["..."]}` (merge
asks for `{"story": "..."}`); and saves the result with the new
`compacted_until` in one transaction. Text that is not valid JSON is used as
the chapter whole, with no facts. Each message is read as its selected swipe
(`content`); images become `[image]`; reasoning and tool cards are left out.
In the web app, `client.ts` passes `memory_due` from the `done` event to the
room alongside the message.

`promptInput` sends only messages with `id > compacted_until` as history and
passes chapters and facts to `Build`, which writes the Memory section as:

```
Story so far:
<story>

Chapters:
[Messages 1–20] <chapter>
[Messages 21–40] <chapter>

Facts:
- <fact>
```

Message numbers are positions in the chat (1-based), computed from message
order, so they stay readable for the user.

## Impacted Files

- [NEW] `docs/plans/memory-compaction.md`: this plan.
- [NEW] `backend/migrations/010_memory_compaction.sql`:
  - `memory_entries`: `kind` (`fact` | `chapter`, default `fact`), `source`
    (`user` | `auto`, default `user`), `from_message` and `to_message`
    (BIGINT, message ids, null for facts), `position` (INT, ordering).
  - `chats`: `auto_memory` (BOOLEAN, default true), `compacted_until`
    (BIGINT, message id, default 0).
  - Reuse check: chapters go in the existing `memory_entries` table (same
    owner, same cascade, same per-chat listing) instead of a new table; the
    story so far reuses `chats.memory_summary`.
- [MODIFY] `backend/src/model/chat.go`: `MemoryEntry.Kind`, `Source`, `FromMessage`, `ToMessage`, `Position`; `Chat.AutoMemory`, `Chat.CompactedUntil`; constants.
- [MODIFY] `backend/src/repository/chat_repository.go`: `Memories` ordered by kind and position; `DeleteMemoriesOfKind`; `LockChat` (`SELECT … FOR UPDATE`); `UpdateCompaction`.
- [NEW] `backend/src/service/chat/memory_compactor.go`: due check, compaction, merge, JSON parsing.
  - Reuse check: `chat_service.go` already holds replies and settings; the
    compactor has its own model call, prompt and rules, so it is its own file
    in the same package and reuses `LLMSource.Active`, `ReplyModel` and
    `repository.Transactions.Run`.
- [MODIFY] `backend/src/service/chat/chat_service.go`: `promptInput` filters history and passes layers; `SaveMemory` takes the three layers; settings accept `auto_memory` and context up to 1,000,000; reply results report `MemoryDue`.
- [MODIFY] `backend/src/service/chat/prompt_builder.go`: `PromptInput.MemoryChapters`, `MemoryFacts` as entries, Memory section layout, three memory sections in the report, `CoveredMessages`.
- [MODIFY] `backend/src/http/handlers/chat/handler.go` and `backend/src/http/routes/router.go`: `POST /chats/:id/memory/compact`; `done` event gets `memory_due`; memory GET/PUT carry layers.
- [MODIFY] `backend/test/service/chat/prompt_builder_test.go`; [NEW] `backend/test/service/chat/memory_compactor_test.go` (fake model); [NEW] `backend/test/service/chat/memory_compactor_live_test.go` (database).
- [MODIFY] `frontend/http/types.ts`, `frontend/http/client.ts`: layers, `compactMemory`, `memory_due`.
- [MODIFY] `frontend/components/chat/ChatSettingsSheet.tsx`: Memory tab with the three layers, Auto summary switch, Summarize now; context warning above 128,000.
- [MODIFY] `frontend/app/chats/[id]/ChatRoom.tsx`: on `memory_due`, call compact in the background and refresh the memory pill.
- [MODIFY] `README.md`, `AGENTS.md` §4 (history after `compacted_until`), `.env.example` unchanged.

## Code Shape

### Before / After

`SaveMemory`

```go
// Before
func (service *ChatService) SaveMemory(ctx context.Context, userID int64, chatID string, summary string, facts []string) error

// After
type MemoryInput struct {
    Story string `json:"story"`
    Chapters []ChapterInput `json:"chapters"`   // id + content; a missing id is deleted
    Facts []FactInput `json:"facts"`            // content + source
    AutoMemory *bool `json:"auto_memory"`
}
func (service *ChatService) SaveMemory(ctx context.Context, userID int64, chatID string, input MemoryInput) error
```

`promptInput` (history part)

```go
// Before
for _, message := range msgs {
    input.History = append(input.History, HistoryMessage{...})
}

// After
for _, message := range msgs {
    if message.ID <= chat.CompactedUntil {
        input.CoveredMessages++
        continue
    }
    input.History = append(input.History, HistoryMessage{...})
}
input.MemoryChapters, input.MemoryFacts = layersFrom(memories, positions)
```

`Reply` / `Regenerate` / `Continue` return value

```go
// Before
(model.ChatMessage, error)
// After
(ReplyOutcome, error) // ReplyOutcome{Message model.ChatMessage; MemoryDue bool}
```

### New

```go
const (
    KeepRawMessages = 20
    CompactAt = 40
    MaxChapters = 8
    ChapterBudgetShare = 0.15
    MergeChapters = 4
    MaxAutoFacts = 5
)

type MemoryChapter struct { Range string; Content string }       // one chapter as Build sees it
func CompactionDue(chat model.Chat, uncovered int) bool          // auto on and uncovered >= CompactAt.
func (service *ChatService) Compact(ctx context.Context, userID int64, chatID string, force bool) (MemoryState, error) // one compaction and, when needed, one merge.
func parseChapter(text string) (chapter string, facts []string)  // JSON or whole text.
func parseStory(text string) string
const CompactionPrompt = "..."                                   // format-only instruction for a chapter.
const MergePrompt = "..."                                        // format-only instruction for the story so far.
```

### Call flow (after)

```
POST /chats/:id/messages → Reply → … → done {message, memory_due}
web: memory_due → POST /chats/:id/memory/compact
└─ ChatService.Compact
   ├─ Transactions.Run: LockChat, load uncovered messages (all but the latest 20; 20 oldest unless force)
   ├─ LLMSource.Active → model.Generate(CompactionPrompt + story + messages)
   ├─ parseChapter → save chapter, new auto facts, compacted_until
   └─ merge needed? → Generate(MergePrompt + story + 4 oldest chapters) → save story, delete those chapters
```

The model call runs outside the transaction; the save re-checks
`compacted_until` under the lock and discards a result that another request
already covered.

### Deleted

`SaveMemory(…, summary string, facts []string)` signature.

### UNVERIFIED

1. That Vercel keeps the compact request alive for a long model call
   (functions default to a time limit). Resolved by a live check in
   production; if it times out, the plan sets `maxDuration` for that route.
2. That `ReplyModel.Model.Generate` (Eino, non-streaming) returns usable text
   from Command Code with tools absent. Resolved by
   `memory_compactor_test.go` against the fake provider and the live check.

## UI/UX Changes (Lo-Fi)

Chat settings → Memory, 390 px:

```
Auto summary                                   [on]
Every 20 messages, older messages become a chapter.
                                  [ Summarize now ]

Story so far
[ textarea ]

Chapters (3)                      covers messages 1–60
┌ Messages 1–20 ─────────────────── × ┐
│ textarea                            │
└─────────────────────────────────────┘
…

Facts
• Raka promised to return the ring   auto  ×
• Mira's scar is on the left hand    user  ×
[ + Add fact ]

                                    [ Save ]
```

Generation tab, context size above 128,000: the warning line under the field.

## Flowchart

```mermaid
flowchart TD
    A[Reply done] --> B{Auto summary on and uncovered ≥ 40?}
    B -- no --> Z[Nothing]
    B -- yes --> C[done event: memory_due]
    C --> D[POST memory/compact]
    D --> E[Oldest 20 uncovered messages + story so far]
    E --> F[Model: chapter + facts]
    F --> G[Save chapter, auto facts, compacted_until]
    G --> H{Chapters > 8 or > 15% budget?}
    H -- yes --> I[Model: merge 4 oldest into story so far]
    I --> J[Save story, delete merged chapters]
    H -- no --> K[Done]
    J --> K
```

## Verification Plan

- `memory_compactor_test.go` (fake provider): due at 40 not 39; keeps 20 raw;
  force works below 40; JSON and non-JSON output; duplicate facts skipped;
  user facts untouched; merge after 9 chapters keeps the edited story text in
  the request; a provider error changes nothing.
- `memory_compactor_live_test.go`: two compactions at once produce one chapter.
- `prompt_builder_test.go`: Memory layout order, ranges, sections, covered
  messages not in history.
- Go build, vet, all tests; migration 010 locally, on the Neon test branch,
  and on main **after the owner approves**.
- Playwright 390 / 1280: a 45-message local chat compacts after a reply;
  Memory tab shows the chapter; edits save; Summarize now; context warning.
- Live: one compaction with the owner's Command Code profile in production.
