# Prompt Library and Proxy Settings

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: named prompts per user with one active (migration 007), prompt title in the preview, proxy (LLM profile) and prompt pickers in chat settings |
| 1.1 | 2026-12-21 | Header: status Done. Migration 007 applied on a Neon branch, then on main (one profile prompt copied as “CommandCode prompt”, active); local browser run passed at 390 px |

## Problem Statement

1. The custom prompt is a single text field on each LLM profile. A user who
   keeps several prompts (one per genre or style) has to paste them in and out,
   and nothing tells them which prompt a chat is using: the prompt preview
   only says `global_prompt`.
2. The owner wants prompts to belong to the user, not to a chat or a
   connection: pick one by its title, and every chat uses it.
3. The proxy (LLM connection) settings are only reachable from Profile → gear.
   There is no way to switch proxy from inside a chat, as Janitor allows.

## Definition of Done

- New table `prompts` (`id`, `user_id`, `title`, `content`, `is_active`,
  timestamps), at most one active per user (partial unique index), cascade on
  user delete. Migration 007 copies every non-empty
  `llm_profiles.custom_prompt` into a prompt titled “<profile name> prompt”;
  the copy from the user's active profile becomes the active prompt.
  `llm_profiles.custom_prompt` is no longer read or written (kept in the
  schema so the copy can be checked; a later migration may drop it).
- API: `GET /prompts` (newest first, active first), `POST /prompts`,
  `PUT /prompts/:id`, `DELETE /prompts/:id`, `PUT /prompts/active {id|null}`
  (`null` = Kepler default). Title 1–80 characters, content 1–20,000.
- Chat replies and the prompt preview use the user's active prompt; with none
  active they use `DefaultGlobalPrompt`. The preview response carries
  `prompt_title` (“Kepler default” when none is active) and the UI shows it.
- Settings page: two tabs, **Proxy** (the existing LLM profiles, without the
  custom-prompt field) and **Prompts** (list with titles, “Use” to activate,
  editor with title, content and token count, Kepler default as an option).
- Chat settings → Generation: a **Proxy** picker (switches the active LLM
  profile) and a **Prompt** picker (switches the active prompt), each with
  “Manage” linking to the settings tab, and a note that both apply to all
  chats.

## Feature Description

Mirrors personas: a user-owned list with one flagged entry. The prompt text is
the user's own; Kepler stores and sends it as given. The default prompt still
only describes format and role (AGENTS.md §4).

## Impacted Files

- `[NEW]` `backend/migrations/007_prompts.sql`. Reuse check: no table holds named prompts; `llm_profiles.custom_prompt` is one text per connection and cannot hold a list.
- `[NEW]` `backend/src/model/prompt.go`, `backend/src/repository/prompt_repository.go`, `backend/src/service/prompt/prompt_service.go`, `backend/src/http/handlers/prompt/handler.go`. Reuse check: persona files (`model/persona.go`, `repository/persona_repository.go`, `service/persona`, `handlers/persona`) were read; prompts copy their layout, but a persona is a story identity with an avatar and is not a prompt.
- `[NEW]` `backend/test/service/prompt/prompt_service_test.go` (validation only, no database).
- `[MODIFY]` `backend/src/service/chat/chat_service.go`: `LLMSource.Active` returns the client only; new `PromptSource` interface (declared here, implemented by `promptsvc`).
- `[MODIFY]` `backend/src/service/chat/prompt_builder.go`: `PromptInput.PromptTitle`, `BuiltPrompt.PromptTitle`.
- `[MODIFY]` `backend/test/service/chat/prompt_builder_test.go`: title passthrough and default title.
- `[MODIFY]` `backend/src/service/llmprofile/llm_profile_service.go`, `backend/src/http/handlers/llmprofile/handler.go`, `backend/src/model/llm_profile.go`: custom prompt removed from input and JSON.
- `[MODIFY]` `backend/src/service/index.go`, `backend/src/app/bootstrap.go`, `backend/src/repository/index.go`, `backend/src/http/routes/router.go`.
- `[MODIFY]` `frontend/http/types.ts`, `frontend/http/client.ts`, `frontend/app/settings/page.tsx`, `frontend/components/chat/ChatSettingsSheet.tsx`.
- `[NEW]` `frontend/components/settings/PromptsPanel.tsx`. Reuse check: the settings page already holds the proxy form (320 lines); the prompt list and editor go in their own component so each file keeps one owner.
- `[MODIFY]` `README.md` (API table).

## Code Shape

Before:
```go
type LLMSource interface {
	Active(ctx context.Context, userID int64) (*external.LLMClient, string, error)
	ActivePrompt(ctx context.Context, userID int64) string
}
```
After:
```go
type LLMSource interface {
	Active(ctx context.Context, userID int64) (*external.LLMClient, error)
}
// PromptSource gives the user's active prompt; ok is false when none is active.
type PromptSource interface {
	Active(ctx context.Context, userID int64) (title, content string, ok bool, err error)
}
type ChatService struct { /* … */ LLM LLMSource; Prompts PromptSource }

type PromptInput struct { /* … */ GlobalPrompt string; PromptTitle string }
type BuiltPrompt struct { /* … */ PromptTitle string `json:"prompt_title"` }
```
New:
```go
type Prompt struct { ID, UserID int64; Title, Content string; IsActive bool; CreatedAt, UpdatedAt time.Time } // model
func (r *PromptRepository) ListByUser(ctx, userID int64) ([]model.Prompt, error)
func (r *PromptRepository) FindOwned(ctx, userID, id int64) (model.Prompt, bool, error)
func (r *PromptRepository) FindActive(ctx, userID int64) (model.Prompt, bool, error)
func (r *PromptRepository) Save(ctx, p *model.Prompt) error            // clears other active flags in one tx
func (r *PromptRepository) SetActive(ctx, userID int64, id *int64) error // nil = none
func (r *PromptRepository) Delete(ctx, userID, id int64) error
func (s *PromptService) List/Save/Delete/SetActive(...)
func (s *PromptService) Active(ctx, userID int64) (string, string, bool, error) // implements chat.PromptSource
```
Call flow: `generate → LLM.Active (client) + Prompts.Active (title, content) → promptInput → Build`.
Deleted: `LLMProfileService.ActivePrompt`, `llmprofile.SaveInput.CustomPrompt`.

## UI/UX Changes (Lo-Fi)

```
Settings            [Proxy] [Prompts]
Prompts                                   [+ New]
(•) Kepler default   format and role only
( ) Uchiha combat    4,047 tokens               Use
( ) Slice of life    1,210 tokens               Use
Edit prompt: Title [________]  Content [________]  1,210 tokens  [Delete] [Save]

Chat settings → Generation
Proxy   [OpenRouter · deepseek ▾]  Manage
Prompt  [Uchiha combat ▾]          Manage
        Applies to all your chats.
Prompt preview: "Prompt: Uchiha combat · ~7,100 tokens"
```

## Flowchart

```
migration 007: llm_profiles.custom_prompt ≠ '' → prompts(title "<name> prompt", active = profile active)
chat reply → active prompt? content : DefaultGlobalPrompt → Build
picker change → PUT /prompts/active → next reply uses it in every chat
```

## Verification Plan

- Go build, vet, tests; builder test covers `prompt_title`.
- Local Postgres: 007 on dev data copies the profile prompt and marks it active; switching to default and back; delete active → falls back to default.
- Browser at 390 px and desktop: create two prompts, switch from chat settings, preview title changes; proxy picker switches profile.
- Neon: run 007 on a branch first, then on `main` before deploying.
