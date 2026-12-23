# Memory Compaction and Token Usage

| | |
|---|---|
| **Version** | 1.9 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-23 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: auto summary every 20 messages into chapters, chapters merged into a story so far, auto facts, all layers editable and used in the prompt; context size cap raised to 1,000,000 with a warning |
| 1.1 | 2026-12-21 | Review fixes. Feature Description: compaction reads each message's selected swipe, replaces images with `[image]`, and drops reasoning and tool cards; the `done` handler in `client.ts` passes `memory_due` to the room |
| 1.2 | 2026-12-21 | Scope: token usage added (title, Problem Statement 5–6, Definition of Done "Token usage", Feature Description, Impacted Files, Code Shape, UI/UX, Verification). Context size: DeepSeek V4 supports 1M, so the warning wording no longer implies 1M is unusual. Migration 010 also adds `chat_messages.usage` and `chats.memory_usage` |
| 1.3 | 2026-12-21 | Approved. Code Shape: `Reply`/`Regenerate`/`Continue` keep their return type; the handler asks `ChatService.MemoryDue` before writing `done` (smaller change, same behaviour); `ReplyOutcome` dropped |
| 1.4 | 2026-12-21 | Code Shape: `MemoryDue` becomes `AfterReply`, which loads the messages once and returns `memory_due` and the chat totals; the `done` event carries both, so the usage bar updates without another request. `auto_memory` is saved through `PATCH /chats/:id/settings` like `web_tools`, not through the memory body. Context length control: preset stops (8k–1M) instead of a 4k-step slider |
| 1.5 | 2026-12-21 | Implemented. Code Shape: `Compact` takes at most 20 messages per call and the web app repeats it while `memory_due` stays true (up to 6 calls), so chats older than this feature catch up; `UpdateSettings` no longer writes `compacted_until`, `memory_usage` or `memory_summary` (a settings save cannot rewind a compaction); `UpdateMessage` also writes `tools` and `usage`. Verification Plan: results recorded |
| 1.6 | 2026-12-21 | Status: Done. Results: migration 010 applied on Neon main after owner approval (4 existing chats, all with Auto summary on), then deployed |
| 1.7 | 2026-12-23 | Bug fix. Definition of Done "Model": output limit 900 → 8,192 tokens because thinking models spend it on reasoning first (production: `gemini-3.8-flash` left 109 characters of broken JSON as a chapter); an answer cut off by the limit, or JSON that cannot be read, is an error and saves nothing. Results (1.7) added |
| 1.8 | 2026-12-23 | Owner request. Definition of Done "Compaction", "When it runs", "Per chat toggle" and "Model": summaries start when the prompt fills 75 % of the chat's context (was: 40 uncovered messages) and stop at 50 %; a summary cut off at 8,192 tokens, or refused because of that limit, is asked once more without a limit; a failed automatic summary waits for 10 more messages and shows its error in the Memory tab. Code Shape, Flowchart and Verification Plan updated |
| 1.9 | 2026-12-23 | Status: Done. Results (1.9) recorded |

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
4. The context size setting stops at 200,000; DeepSeek V4 (Pro and Flash)
   supports 1,000,000, and the owner wants to use it.
5. A chat shows nothing about tokens: how full the context is, what one reply
   cost in input and output, or what the chat has used in total.
6. The only token numbers anywhere are Prompt preview estimates.

## Definition of Done

- **Layers.** A chat's memory has three layers, all shown in Chat settings →
  Memory, all editable, all sent in the Memory section of the system message
  in this order:
  1. **Story so far** — `chats.memory_summary` (existing column).
  2. **Chapters** — one summary per compacted block of messages, oldest first,
     each labelled with its message range.
  3. **Facts** — short lasting facts (names, relationships, promises, injuries,
     items). Each is marked `auto` (written by compaction) or `user`.
- **Compaction.** The latest **20 messages are always sent in full**. When the
  next prompt would fill **75 %** of the chat's context (context length minus
  the room kept for the reply), or would already drop messages, the oldest
  messages become chapters of at most 20 messages each until the prompt is
  below **50 %**. The size is the one Prompt preview shows. It needs at least
  10 messages older than the latest 20. Messages covered by a chapter are no
  longer sent to the model. Context length is the only setting.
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
- **After a failure.** The web app stores the error and the message count for
  that chat in the browser, tries again only after 10 more messages, and shows
  the error in the Memory tab. Summarize now always works; a success clears it.
- **Model.** Compaction uses the chat's active proxy profile and model, not
  streamed, no reasoning effort sent, temperature 0.3, at most 8,192 output
  tokens (thinking models reason anyway and count it here). An answer that
  stops at that limit, or broken JSON, is never saved. When the limit is the
  cause (cut off there, or the provider answers 400 or 422), the request is sent
  once more without a limit from Kepler. The
  summary is written in the language of the chat. A failure returns an English
  API error, is logged with chat id, changes nothing, and never affects
  replies. Two compactions of one chat never run at once (row lock).
- **Safety.** The compaction instruction describes format only, never a
  bypass of provider policies. Summaries are stored per chat and never shared
  with other users or chats.
- **Context size.** The setting accepts 2,000–1,000,000 tokens. Above 128,000
  the settings sheet shows: "Every reply resends up to this many tokens. Check
  that your model supports it; long prompts cost more and their middle is
  followed less closely." Default stays 32,000. With Auto summary on, a chat
  rarely needs more; turning it off sends raw history up to this size.
- **Token usage.**
  - Every model call records `{input, cached, output, reasoning, estimated}`
    from the provider's usage (`stream_options.include_usage`, mapped by Eino
    to `ResponseMeta.Usage`). Tool rounds in one reply are summed; the
    context fill uses the **last** round's input. A provider that sends no
    usage gets Kepler's estimate, marked `estimated: true` and shown with `≈`.
  - Usage is stored on the assistant message and on each swipe, so totals
    count every swipe that was generated. Compaction calls add to
    `chats.memory_usage`.
  - Chat room: a thin bar under the header shows the last prompt against the
    chat's context size, for example `41.2k / 1M · 4%`; it turns to the warning
    colour from 80 %. Tapping it opens a sheet with: Context (last prompt,
    context size, percent), Last reply (input, cached, output, reasoning), and
    This chat (total input, total output, summary calls). Before the first
    reply the bar shows the Prompt preview estimate with `≈`.
  - The `done` event's message carries `usage`; the chat detail carries
    `totals`.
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

Usage is read in `reply_graph.go`'s model node: the last streamed chunk with
`ResponseMeta.Usage` gives that round's numbers; `ReplyResult.Usage` sums the
rounds and keeps the last round's input as `Context`. Totals are summed in Go
from the loaded messages' swipes plus `chats.memory_usage`; no extra query.

## Impacted Files

- [NEW] `docs/plans/memory-compaction.md`: this plan.
- [NEW] `backend/migrations/010_memory_compaction.sql`:
  - `memory_entries`: `kind` (`fact` | `chapter`, default `fact`), `source`
    (`user` | `auto`, default `user`), `from_message` and `to_message`
    (BIGINT, message ids, null for facts), `position` (INT, ordering).
  - `chats`: `auto_memory` (BOOLEAN, default true), `compacted_until`
    (BIGINT, message id, default 0), `memory_usage` (JSONB, default `{}`).
  - `chat_messages`: `usage` (JSONB, default `{}`); swipes keep their own
    `usage` inside the existing `swipes` JSONB.
  - Reuse check: chapters go in the existing `memory_entries` table (same
    owner, same cascade, same per-chat listing) instead of a new table; the
    story so far reuses `chats.memory_summary`.
- [MODIFY] `backend/src/model/chat.go`: `MemoryEntry.Kind`, `Source`, `FromMessage`, `ToMessage`, `Position`; `Chat.AutoMemory`, `Chat.CompactedUntil`, `Chat.MemoryUsage`; `ChatMessage.Usage`, `Swipe.Usage`; type `TokenUsage` with a JSONB valuer; constants.
  - Reuse check for `TokenUsage`: `schema.TokenUsage` (Eino) has the numbers but no `estimated` flag and no JSONB valuer, and the model package must not import Eino.
- [MODIFY] `backend/src/service/chat/reply_graph.go`: read `ResponseMeta.Usage` per round; `ReplyResult.Usage`; estimate when absent.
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
- [MODIFY] `frontend/app/chats/[id]/ChatRoom.tsx`: on `memory_due`, call compact in the background and refresh the memory pill; render the usage bar.
- [NEW] `frontend/components/chat/ContextUsage.tsx`: the bar and its sheet.
  - Reuse check: the header pills (`memory`) are buttons without a meter; the
    bar needs its own component so the room stays a layout.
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

`Reply` / `Regenerate` / `Continue` keep `(model.ChatMessage, error)`. The
handler calls the new `MemoryDue` before it writes `done`:

```go
func (service *ChatService) AfterReply(ctx context.Context, userID int64, chatID string) (bool, ChatTotals) // memory due and chat totals; false and zero on error (logged).
```

### New

```go
const (
    KeepRawMessages = 20
    MinCompactMessages = 10
    CompactShare = 0.75
    CompactTargetShare = 0.5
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

Usage

```go
type TokenUsage struct {                    // DB (chat_messages.usage, swipes, chats.memory_usage)
    Input int `json:"input"`
    Cached int `json:"cached"`
    Output int `json:"output"`
    Reasoning int `json:"reasoning"`
    Context int `json:"context"`           // last round's input: the context fill
    Estimated bool `json:"estimated,omitempty"`
}
func (usage TokenUsage) Add(other TokenUsage) TokenUsage
type ChatTotals struct { Input, Output, Reasoning, MemoryCalls int; Estimated bool } // per-request, in ChatDetail
func Totals(messages []model.ChatMessage, memoryUsage model.TokenUsage) ChatTotals
```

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

Chat room, under the header:

```
Mira · As Raka                         0 memories  ≡
▓▓▓▓░░░░░░░░░░░░░░░░░░░░░░░░░░░░  41.2k / 1M · 4%
```

Tap → sheet:

```
Context        41,203 of 1,000,000 tokens (4%)
Last reply     input 41,203 (cached 38,912) · output 412 · reasoning 1,020
This chat      input 1.24M · output 18.3k · 3 summary calls
≈ marks numbers estimated by Kepler when the provider sent none.
```

## Flowchart

```mermaid
flowchart TD
    A[Reply done] --> B{Auto summary on and context ≥ 75 %?}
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
- `reply_graph_test.go`: the fake provider sends a usage chunk → the reply
  carries it; two tool rounds sum input and keep the last as context; no usage
  chunk → estimated.
- `chat` totals test: swipes and memory usage are counted.
- Playwright: the bar fills from a reply's usage and opens the sheet at 390 px.
- Live: one compaction and one reply's usage with the owner's Command Code
  profile in production (does Command Code send usage? If not, `≈` shows).

### Results (1.5)

- Unit: `memory_compactor_test.go` (due rule, JSON / fenced / plain parsing,
  totals over swipes, Memory layout), `reply_graph_test.go` (provider usage,
  two tool rounds summed with the last input as context, estimate without
  usage). Live (local Postgres, fake provider): oldest 20 summarized and 20
  kept raw, covered messages left out of the prompt, two concurrent calls
  write one chapter, force below 40, refusal with only 20 left, merge keeps
  the edited story and the 4 oldest chapters, provider error saves nothing,
  saving keeps chapter ranges and rejects forged chapter ids. All Go tests pass.
- Local API and Playwright (390 / 1280): the 41st message's reply sent
  `memory_due`; the web app compacted in the background (pill showed
  "summarizing…"), the Memory tab showed `Messages 1–20` and an `auto` fact;
  editing that fact turned it into `user`; the bar showed the provider's
  numbers (`41.2K / 32K · 100%`, cached 38,912) and `≈` before the first
  reply; choosing 1M showed the warning and saved `context_size = 1000000`.
  Earlier tours (menu, lore, settings-in-chat) still pass.
- Migration 010 applied locally, on the Neon test branch, and on Neon main after owner approval.

### Results (1.7)

- Unit: broken `{"chapter": …` and `{"story": …` text gives an empty result;
  valid JSON, fenced JSON and plain text are read as before.
- Live (local Postgres, fake provider): `finish_reason: length` and broken JSON
  both return 502 and leave `compacted_until`, chapters and facts unchanged;
  the request carries `max_tokens: 8192`.

### Code Shape (1.8)

Before:

```go
const CompactAt = 40
func CompactionDue(chat model.Chat, uncovered int) bool
```

After:

```go
// service/chat/chat_memory_service.go
const ( MinCompactMessages = 10; CompactShare = 0.75; CompactTargetShare = 0.5 )
func (service *ChatMemoryService) due(ctx, chat, uncovered int, share float64) bool // auto summary on, enough old messages, prompt at or above share
func ContextShare(built agent.BuiltPrompt, chat model.Chat) float64                 // 1 when messages were dropped

// service/agent/memory_service.go
func generateMemory(...) // tries memoryTokens, then no limit
```

```ts
// frontend/lib/summary.ts
readSummaryFailure(chatId): SummaryFailure | null
writeSummaryFailure(chatId, failure | null): void
```

Call flow: `AfterReply` / `State` → `due(0.75)` → `Prompt.Load` → `agent.Build`
→ `ContextShare`. `Compact` runs while `due(0.5)`, so the web app's existing
loop over `memory_due` goes on until the target; its cap is 40 rounds.

Deleted: `CompactAt`, `CompactionDue`.

Reuse check: `lib/summary.ts` is new because the failure belongs to the browser
that makes the automatic calls; a column would need a migration for a value
that only this loop reads.

### Verification (1.8)

- Live tests (local Postgres, fake provider): not due at 25 long messages, due
  at 45; many short messages are not due; compaction repeats down to 50 %;
  auto summary off is never due; cut off or refused at the limit → second
  request without `max_tokens` is saved; both cut off → 502, nothing saved.
- Playwright 390 / 1440: a failed automatic summary is not repeated by the next
  reply, the Memory tab shows the error, Summarize now clears it.

### Results (1.9)

- All Go tests pass, including the live tests listed under Verification (1.8).
- Playwright 390 / 1440, no page errors: after a failed automatic summary the
  next reply and a reload made no further call; 10 messages later it was tried
  again and saved; the Memory tab showed the error; Summarize now cleared it; a
  45-message chat with 128K context made no call.
- Production: the 8,192-token limit from 1.7 produced a complete chapter with
  `gemini-3.8-flash` (863 characters).
