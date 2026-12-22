# Greeting Versions and Single-Brace Names

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan from the owner's report: greetings as versions of the first message (with a repair for chats that already started), and `{user}` / `{char}` replaced like `{{user}}` / `{{char}}` |
| 1.1 | 2026-12-22 | Done. Code Shape: a character with one greeting keeps a plain first message (no versions). Verification Plan: results recorded |
| 1.2 | 2026-12-22 | Feature Description: the repair needs a matching greeting; a message that matches none is left alone (`message-delete.md`, Problem Statement 3) |

## Problem Statement

1. A character with more than one greeting can only be started on one, chosen
   on the profile page. Inside the chat, the first message shows `1/1`, so the
   user cannot switch to another greeting, as Janitor allows.
2. Many imported cards write `{user}` and `{char}` with single braces. Kepler
   replaces only `{{user}}` / `{{char}}`, so the chat shows `{user}` literally
   and the model reads it too.

## Definition of Done

- A new chat's first message carries **every greeting as a version**, starting
  at the one chosen on the profile (`greeting_index`). The version arrows on
  that message switch greetings while it is the newest message, exactly like
  reply versions.
- A chat that already started before this change, whose **only** message is
  a greeting with no versions, gets the character's greetings as versions the
  next time it is opened (selected version = the greeting it shows). Chats
  with any other message are left alone.
- "Write another version" on a greeting still asks the model, adding a version
  after the greetings.
- `{user}`, `{char}`, `{{user}}`, `{{char}}` (any case, spaces inside allowed)
  are all replaced, in the prompt (`fill`) and in the web app (`fillNames`).
- Tests in `backend/test/service/chat/` cover both; no migration.

## Feature Description

`ChatService.Start` builds the first message from all greetings:
`Swipes = [greeting 0 … greeting n-1]`, `Select(index)`. `ChatService.Get`
repairs an untouched chat: one message, role assistant, no swipes, character
with ≥ 2 greetings → swipes from the greetings, index = the greeting whose
content equals the message (no match: unchanged), saved with
`updateMessage`. Both name patterns become `(?i)\{\{?\s*char\s*\}?\}` and
`(?i)\{\{?\s*user\s*\}?\}` (braces must balance: `{user}` or `{{user}}`).

## Impacted Files

- [NEW] `docs/plans/greeting-versions.md`: this plan.
- [MODIFY] `backend/src/service/chat/chat_service.go`: `Start` (swipes), `Get` (repair through `greetingVersions`).
- [MODIFY] `backend/src/service/chat/prompt_builder.go`: name patterns.
- [MODIFY] `frontend/lib/utils.ts`: `fillNames` patterns.
- [MODIFY] `backend/test/service/chat/prompt_builder_test.go`, [NEW] `backend/test/service/chat/greeting_versions_live_test.go`.

## Code Shape

```go
// Before (Start)
first = &model.ChatMessage{Role: model.RoleAssistant, Content: character.Greetings[index].Content}
// After
first = greetingMessage(character.Greetings, index)

func greetingMessage(greetings []model.CharacterGreeting, index int) *model.ChatMessage // all greetings as swipes, index selected.
func (service *ChatService) repairGreeting(ctx context.Context, chat model.Chat, messages []model.ChatMessage) []model.ChatMessage // per-request; saves once.
```

```go
// Before
charTag = regexp.MustCompile(`(?i)\{\{\s*char\s*\}\}`)
// After
charTag = regexp.MustCompile(`(?i)\{\{\s*char\s*\}\}|\{\s*char\s*\}`)
```

```ts
// After
text.replace(/\{\{\s*char\s*\}\}|\{\s*char\s*\}/gi, char).replace(/\{\{\s*user\s*\}\}|\{\s*user\s*\}/gi, user)
```

Call flow: `POST /chats` → `Start` → `greetingMessage`; `GET /chats/:id` →
`Get` → `repairGreeting` (only for an untouched single-greeting chat).

Deleted: nothing.

## UI/UX Changes (Lo-Fi)

First message of a 7-greeting character:

```
Talia, Circe, Nira, Damon
<greeting 1>
↻  ✎  ⧉   ‹ 1/7 ›
```

## Flowchart

```mermaid
flowchart TD
    A[Start chat with greeting k] --> B[First message: all greetings as versions, k selected]
    C[Open an older chat] --> D{Only one message, a greeting, no versions?}
    D -- yes --> E[Attach greetings as versions, select the matching one]
    D -- no --> F[Unchanged]
```

## Verification Plan

- Live test: Start with 3 greetings and index 1 → 3 swipes, `1` selected;
  repair attaches greetings to an untouched chat and leaves a chat with a
  reply alone.
- `prompt_builder_test.go`: `{user}`, `{{ user }}`, `{CHAR}` replaced; `{username}` not.
- Playwright 390: swipe through greetings on a new chat.

### Results (1.1)

- `greeting_versions_live_test.go` (2 tests), `TestBuild_ReplacesSingleAndDoubleBraceNames` and every other Go test pass.
- Playwright 390: a 3-greeting chat opened at `1/3`; Next version showed `2/3` with the second greeting; `{char}` and `{user}` showed the character and persona names; no page errors.
