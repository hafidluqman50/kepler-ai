# Initial Scaffold

| | |
|---|---|
| **Version** | 1.0 |
| **Status** | Implemented |
| **Date Created** | 2026-12-19 |
| **Last Updated** | 2026-12-19 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-19 | Initial draft: backend, frontend, schema, prompt builder, design tokens |

## Problem Statement

Start Kepler AI, a mobile-first character chat app, with a Go backend and a
Next.js frontend that follow the PulsarFi repository conventions.

## Definition of Done

- `go build ./...`, `go vet ./...` and `go test ./test/...` pass.
- `npm run lint` and `npm run build` pass in `frontend/`.
- A user can register, edit personas, create a character (markdown
  description, definition, greetings, lorebook), start a chat, stream replies,
  regenerate, change generation settings, edit memory and preview the prompt.

## Feature Description

- Auth: email + password, bcrypt, HS256 JWT (7 days). Registration requires
  confirming age 18+ and creates a default persona.
- Characters: public/private, definition visibility toggle, 1–10 greetings,
  up to 100 lorebook entries (keys or always-active). Greetings and lorebook
  are replaced as a whole on save.
- Chats: per-chat temperature, max tokens, context size, top-p, top-k,
  repetition and frequency penalty, author's note + depth, reply length,
  memory summary and memory facts.
- LLM: any OpenAI-compatible `/chat/completions`, streamed over SSE to the client.

## Impacted Files

All new. Backend `backend/**`, frontend `frontend/**`, `README.md`, `AGENTS.md`.

## Code Shape

```go
// service/chat/prompt_builder.go — pure, tested in test/service/chat
func Build(in PromptInput) BuiltPrompt
func EstimateTokens(s string) int

// service/external/llm_client.go
func (c *LLMClient) Stream(ctx, msgs []Message, p Params, onDelta func(string) error) (string, error)

// service/chat/chat_service.go
func (s *ChatService) Reply(ctx, userID, chatID int64, content string, onDelta func(string) error) (model.ChatMessage, error)
func (s *ChatService) Regenerate(ctx, userID, chatID int64, onDelta func(string) error) (model.ChatMessage, error)
func (s *ChatService) Preview(ctx, userID, chatID int64) (BuiltPrompt, error)
```

Call flow for a reply:
`POST /chats/:id/messages` → `chathandler.SendMessage` → `ChatService.Reply`
→ `promptInput` (repositories) → `Build` → `LLMClient.Stream` → SSE `delta`
events → save reply → SSE `done`.

## UI/UX Changes

Routes: `/`, `/login`, `/register`, `/explore`, `/characters/[id]`,
`/characters/new`, `/chats`, `/chats/[id]` (settings sheet with
Generasi / Memori / Pratinjau prompt), `/personas`. Tokens from getdesign.md
Suno in `frontend/app/globals.css`.

## Flowchart

```mermaid
flowchart LR
  UI[Next.js] -->|JSON + SSE| API[Go / Gin]
  API --> DB[(PostgreSQL)]
  API --> LLM[OpenAI-compatible model]
```

## Verification Plan

- `backend/test/service/chat/prompt_builder_test.go`: order, placeholders,
  lore activation, author's note depth, oldest-first truncation.
- `backend/test/service/external/llm_client_test.go`: SSE parsing, request
  params, missing key.
- Manual: run both apps, register, create a character, chat.

## Not in this scaffold

- Image upload (avatars, covers and description images take URLs for now).
- Google / Discord sign-in.
- Automatic memory extraction from chats.
- Rate limiting and content moderation.
