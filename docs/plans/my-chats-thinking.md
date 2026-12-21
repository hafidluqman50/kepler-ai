# My Chats Page, Thinking Mode, Swipes and Continue

| | |
|---|---|
| **Version** | 1.5 |
| **Status** | Done |
| **Date Created** | 2026-12-20 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-20 | Initial plan: My Chats page with continue cards and per-character groups, continue-latest on the character page, home row, per-chat thinking mode with streamed reasoning, animated typing dots |
| 1.1 | 2026-12-20 | Title, Problem Statement 4–5, Definition of Done, Impacted Files, Code Shape, UI, Flowchart, Verification: added reply swipes (regenerate keeps every version, ‹ n/m › picker), truncation flag from `finish_reason: length`, and a Continue action |
| 1.2 | 2026-12-21 | Code Shape: `ChatService.Characters` renamed `ChattedCharacters` (clashed with the `Characters` repository field); ids in signatures become UUID strings per uuid-ids-domains.md |
| 1.3 | 2026-12-21 | Header: status Done (deployed e4abd85 after migration 005) |
| 1.4 | 2026-12-21 | Definition of Done: two fixes found in use. (1) With thinking on, replies were cut off: providers count reasoning tokens inside `max_tokens`, so a chat at 600 tokens with medium thinking had about 250 left for the visible reply (production chat `3871f01b…`: 1,204 reasoning characters, reply cut at 1,199). The request now adds a reasoning budget on top of the chat's reply limit (low 1,024, medium 2,048, high 4,096 tokens) through `chat.ReplyTokenLimit`, which the prompt's context reservation uses too. (2) User bubbles showed raw Markdown (`*Aku melihatnya.*`); they now render through the same `Markdown` component as replies. Verification: `TestReplyTokenLimit_AddsReasoningBudget`; Playwright checks an italic user message |
| 1.5 | 2026-12-21 | Definition of Done, Impacted Files, UI/UX: chat room menu like Janitor's. The header's settings button becomes a menu (Chat settings, Chat memory, New chat, All chats). New chat starts a chat with the same character and persona (first greeting) and opens it; All chats opens a sheet listing this character's chats with the current one marked and a New chat row. `ChatSettingsSheet` takes `initialTab` so Chat memory opens on Memory. The per-chat row from `app/chats/page.tsx` moves to `components/chat/ChatRow.tsx`, now used by both (reuse check: `ChatCard` is the large home card and does not fit a list). New: `components/chat/ChatMenu.tsx`, `components/chat/ChatListSheet.tsx`. No backend change: `GET /chats?character_id=` and `POST /chats` already exist. Verification: Playwright opens the menu at 390 and 1280 px, starts a new chat, opens All chats and switches chats |

## Problem Statement

1. `/chats` is a bare list of chat titles: no character avatar, no last
   message, no persona, no grouping. A user with many chats cannot see which
   characters they talk to, how many chats each has, or pick up the latest
   one. The character page only offers "start chat", so every visit creates a
   new chat. The home feed (`/explore`) has no way back into recent chats.
2. Reasoning models (DeepSeek R1, o-series, Claude/Gemini via OpenRouter,
   Qwen3) can think before answering, but Kepler neither asks for it nor shows
   it. Reasoning chunks (`delta.reasoning_content`, `delta.reasoning`) are
   dropped, so the reply sits on an empty bubble while the model thinks, and
   `<think>` blocks from local models leak into the reply text.
3. The "waiting for reply" indicator is a static grey pill.
4. Replies that hit `max_tokens` stop mid-sentence with no sign and no way to
   carry on.
5. Regenerate deletes the previous reply. Users cannot compare versions or go
   back to an earlier one (Janitor and SillyTavern call these swipes).

## Definition of Done

- `GET /api/v1/chats` returns chat summaries: chat fields plus `character`
  (id, name, chat_name, tagline, avatar_url, is_public), `persona` (id, name,
  avatar_url or null), `message_count`, `last_message` (first 240 chars) and
  `last_role`. Query: `character_id`, `q` (character name, ILIKE), `limit`
  (1–100, default 50), `offset`.
- `GET /api/v1/chats/characters` returns one row per character the user has
  chatted with: character fields, `chat_count`, `message_count`,
  `last_chat_at`, `latest_chat_id`. Query: `q`, `sort` = `latest` (default) |
  `most` | `name`.
- `/chats` ("Chat saya"): totals line, search, sort, a "Lanjutkan" strip of the
  three latest chats (avatar, name, relative time, last message, "sebagai
  <persona>"), and "Semua karakter": expandable rows that load that
  character's chats on open, each linking to the chat, plus "Chat baru".
  "Privat" badge for characters that are not public. Empty state kept.
- `/explore`: signed-in users with chats see a "Chat saya" strip on top with
  "Lihat semua".
- Character page: when the user has chats with the character, the primary
  button is "Lanjutkan chat terakhir" and "Mulai chat baru" is secondary.
- Chat setting `reasoning` = `off` | `low` | `medium` | `high`, default `off`
  (migration 005). Off sends nothing. Otherwise the request carries
  `reasoning: {"effort": …}` for OpenRouter base URLs and `reasoning_effort`
  for every other provider.
- The stream parser reads `delta.reasoning_content` and `delta.reasoning`, and
  splits `<think>…</think>` at the start of `content` into reasoning. SSE adds
  event `reasoning` `{text}`. The reasoning is saved on the assistant message
  (`chat_messages.reasoning`) and is never sent back to the model.
- Chat UI: a "Berpikir" pill in the composer toggles off ↔ medium; the level
  is chosen in chat settings. Replies with reasoning show a collapsible
  "Proses berpikir" block, open and live while the model is thinking.
- Swipes: `chat_messages.swipes` (JSONB array of `{content, reasoning,
  truncated}`) and `swipe_index`. Regenerate appends a new swipe to the last
  assistant message instead of deleting it (at most 20; the oldest
  unselected one is dropped). `content`, `reasoning` and `truncated` always
  mirror the selected swipe, so prompt assembly is unchanged.
  `PUT /chats/:id/messages/:mid/swipe {index}` selects one; only the newest
  assistant message can be swiped. The UI shows `‹ n/m ›` under it, and
  swiping right past the last version regenerates.
- Truncation: the stream's `finish_reason: "length"` sets `truncated` on the
  reply. The UI marks it "Terpotong" with a "Lanjutkan" button.
- Continue: `POST /chats/:id/continue` (SSE) asks the model to carry on the
  newest assistant message. `PromptInput.Continue` makes `Build` add one
  English system instruction after the history (format only, no character
  text). The new text is appended to the selected swipe and `truncated` is
  recomputed.
- Waiting indicator: three animated dots, still under
  `prefers-reduced-motion`.

### Chat menu (1.5)

- The chat header has a menu: Chat settings, Chat memory, New chat, All chats.
- New chat starts a fresh chat with the same character and persona and opens it.
- All chats lists this character's chats (current one marked) with a New chat row.

### Fixes (1.4)

- Thinking does not eat the reply: the request's `max_tokens` is the chat's
  reply limit plus a reasoning budget (low 1,024, medium 2,048, high 4,096).
- User messages render Markdown like replies.

## Feature Description

Grouping and counting run in SQL (one query each), so the page stays fast
with hundreds of chats. The per-character chat list loads lazily on expand
through `GET /chats?character_id=`.

Reasoning is opt-in per chat because many providers reject the reasoning
parameters for models that do not reason. Models that think anyway (DeepSeek
R1) are shown regardless of the setting.

## Impacted Files

- `[NEW]` `backend/migrations/005_reasoning.sql`: `chats.reasoning`, `chat_messages.reasoning`.
  Reuse check: no existing column holds either; a migration is required.
- `[MODIFY]` `backend/src/model/chat.go`: `Chat.Reasoning`, `ChatMessage.Reasoning`.
- `[MODIFY]` `backend/src/repository/chat_repository.go`: `Summaries`, `CharacterGroups`.
  Reuse check: `ListByUser` returns bare rows and cannot join or aggregate; it is
  replaced by `Summaries`.
- `[MODIFY]` `backend/src/service/chat/chat_service.go`: `List(filter)`, `Characters`, settings `reasoning`, reasoning passed through `generate`, swipes on regenerate, `Continue`, `SelectSwipe`.
- `[MODIFY]` `backend/src/service/chat/prompt_builder.go`: `PromptInput.Continue`, `ContinueInstruction`.
- `[MODIFY]` `backend/test/service/chat/prompt_builder_test.go`: continue instruction placement.
- `[MODIFY]` `backend/src/service/external/llm_client.go`: `Params.Reasoning`, `Delta`, `StreamResult`, think-tag splitter.
- `[MODIFY]` `backend/src/http/handlers/chat/handler.go`: list query parsing, `Characters`, SSE `reasoning`.
- `[MODIFY]` `backend/src/http/routes/router.go`: `GET /chats/characters`, `POST /chats/:id/continue`, `PUT /chats/:id/messages/:mid/swipe`.
- `[MODIFY]` `backend/src/repository/chat_repository.go` also: `LastMessage`, `UpdateMessage`; `DeleteLastAssistant` deleted.
- `[MODIFY]` `backend/test/service/external/llm_client_test.go`: reasoning params and parsing.
- `[MODIFY]` `frontend/http/types.ts`, `frontend/http/client.ts`: `ChatSummary`, `CharacterChats`, `onReasoning`.
- `[NEW]` `frontend/lib/time.ts`: `timeAgo` (Intl.RelativeTimeFormat "id"). Reuse check: no date helper exists in `lib/`.
- `[NEW]` `frontend/components/chat/ChatCard.tsx`: continue card used on `/chats` and `/explore`. Reuse check: no chat card exists; `CharacterCard` shows characters, not chats.
- `[NEW]` `frontend/components/chat/TypingDots.tsx`. Reuse check: no loading indicator component exists.
- `[MODIFY]` `frontend/app/chats/page.tsx`, `frontend/app/explore/page.tsx`, `frontend/app/characters/[id]/CharacterProfile.tsx`, `frontend/app/chats/[id]/ChatRoom.tsx`, `frontend/components/chat/ChatSettingsSheet.tsx`, `frontend/app/globals.css`.

## Code Shape

Before:
```go
func (r *ChatRepository) ListByUser(ctx context.Context, userID int64) ([]model.Chat, error)
func (s *ChatService) List(ctx context.Context, userID int64) ([]model.Chat, error)
func (c *LLMClient) Stream(ctx context.Context, msgs []Message, p Params, onDelta func(string) error) (string, error)
func (s *ChatService) Reply(ctx, userID, chatID int64, content string, onDelta func(string) error) (model.ChatMessage, error)
```

After:
```go
type ChatFilter struct { CharacterID int64; Query string; Limit, Offset int }
type ChatSummary struct { /* chat columns, Character, Persona, MessageCount, LastMessage, LastRole */ }
type CharacterChats struct { /* character columns, ChatCount, MessageCount, LastChatAt, LatestChatID */ }
func (r *ChatRepository) Summaries(ctx context.Context, userID int64, f ChatFilter) ([]ChatSummary, error)
func (r *ChatRepository) CharacterGroups(ctx context.Context, userID int64, q, sort string) ([]CharacterChats, error)

func (s *ChatService) List(ctx context.Context, userID int64, f repository.ChatFilter) ([]repository.ChatSummary, error)
func (s *ChatService) ChattedCharacters(ctx context.Context, userID int64, q, sort string) ([]repository.CharacterChats, error)

type Delta struct { Text, Reasoning string }          // one streamed chunk
type StreamResult struct { Text, Reasoning string; Truncated bool } // the whole reply
func (c *LLMClient) Stream(ctx context.Context, msgs []Message, p Params, onDelta func(Delta) error) (StreamResult, error)
func (s *ChatService) Reply(ctx, userID, chatID int64, content string, onDelta func(external.Delta) error) (model.ChatMessage, error)
```

Call flow: `handler.SendMessage → ChatService.Reply → generate → LLMClient.Stream
→ onDelta(Delta) → SSE "delta" | "reasoning" → save ChatMessage{Content, Reasoning}`.

```go
type Swipe struct { Content, Reasoning string; Truncated bool }    // model, JSONB element
func (s *ChatService) Continue(ctx, userID, chatID int64, onDelta func(external.Delta) error) (model.ChatMessage, error)
func (s *ChatService) SelectSwipe(ctx, userID, chatID, messageID int64, index int) (model.ChatMessage, error)
func (r *ChatRepository) LastMessage(ctx context.Context, chatID int64) (model.ChatMessage, bool, error)
func (r *ChatRepository) UpdateMessage(ctx context.Context, msg *model.ChatMessage) error
```

Deleted: `ChatRepository.ListByUser`, `ChatRepository.DeleteLastAssistant`.

`UNVERIFIED`: OpenRouter's `reasoning.effort` and the `reasoning_effort` field are
taken from provider docs; covered by the request-body test, not by a live call.

## UI/UX Changes (Lo-Fi)

```
Chat saya                          [cari karakter…] [Terbaru ▾]
12 karakter · 48 percakapan
Lanjutkan
[(o) Ava · 3 menit   ] [(o) Arsa · 1 jam ] [(o) Mira · kemarin]
[ last message…      ] [ …               ] [ …                ]
[ sebagai Luqman     ]
Semua karakter
[img] Ava  (Privat)  12 chat · 340 pesan                     [v]
      ├ "Adam akhirnya…"  3 menit · 65 pesan · sebagai Luqman >
      └ + Chat baru
```

Composer: `[Sebagai Luqman] [Sedang] [✦ Berpikir] ……… [↑]`
Reply: `▸ Proses berpikir` (collapsible) above the text; dots `• • •` while waiting.
Under the newest reply: `[↻] [⧉]  ‹ 2/3 ›` and, when cut off, `Terpotong · [Lanjutkan]`.

## Flowchart

```
open /chats → GET /chats/characters + GET /chats?limit=3
expand row → GET /chats?character_id=X
character page → GET /chats?character_id=X&limit=1 → latest? "Lanjutkan" : "Mulai chat"
send → stream: reasoning* → delta* → done{message with reasoning}
regenerate → stream → append swipe, select it
swipe ‹ › → PUT …/swipe → content = swipes[i]; › on the last one → regenerate
Lanjutkan → POST /continue → stream → appended to the selected swipe
```

## Verification Plan

- `go build ./... && go vet ./... && go test ./...` (Go 1.27.4): Stream sends
  `reasoning_effort` / `reasoning.effort` only when on; parses
  `reasoning_content`, `reasoning` and `<think>` blocks.
- Local Postgres: migration 005 applies; list, filter, groups and sorts return
  the expected rows (two characters, three chats).
- Local fake LLM that streams reasoning, then text: the UI shows live thinking,
  then the reply; reload keeps the collapsible block.
- Playwright at 390 px and desktop: `/chats`, `/explore` strip, character page
  buttons, typing dots.
- Swipes: regenerate twice gives three swipes; selecting 1 makes the next
  prompt use swipe 1. Continue after a `length` finish appends text and clears
  `truncated` (fake LLM sends `finish_reason`).
- Apply migration 005 on Neon before deploying.
