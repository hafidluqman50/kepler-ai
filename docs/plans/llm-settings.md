# LLM Settings in the Database

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Implemented |
| **Date Created** | 2026-12-19 |
| **Last Updated** | 2026-12-23 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-19 | Per-user LLM profiles replace `LLM_*` / `GLOBAL_PROMPT` env vars |
| 1.1 | 2026-12-23 | New section "Command Code Session ID": the provider refuses requests without one since 2026-12-23 00:00 UTC |

## Problem Statement

The model, base URL and API key were read from `backend/.env`, so every
user shared one provider and changing it meant a redeploy. Like Janitor AI,
each user should bring their own OpenAI-compatible endpoint and switch
between several.

## Definition of Done

- Table `llm_profiles` (migration 003): name, base URL, encrypted API key,
  key hint, model, custom prompt, one active profile per user.
- `/api/v1/llm-profiles` CRUD, `/:id/activate`, `/test` (tiny completion)
  and `/models` (provider's `GET /models`); a stored key is reusable for
  test/models via `profile_id`.
- Keys encrypted with AES-256-GCM (`src/secret`, `ENCRYPTION_KEY`); never in
  any response.
- User-supplied URLs go through `external.SafeHTTPClient`: private,
  loopback, link-local and CGNAT addresses blocked, https required, unless
  `APP_ENV=development`.
- Chat uses the active profile; with none, the SSE error carries
  `code: "llm_not_configured"` and the chat page links to `/settings`.
- Regenerate keeps the old reply when the provider fails.
- `LLM_*` and `GLOBAL_PROMPT` removed from `.env.example`.

## Notes

- Changing `ENCRYPTION_KEY` makes stored keys unreadable; users would have
  to enter them again.
- The custom prompt replaces `DefaultGlobalPrompt` only; character,
  persona, lore and memory sections are unchanged.

## Command Code Session ID

Since 2026-12-23 00:00 UTC, Command Code's Provider API answers 400
`session_id_required` on GOAT, Pro and Max when `/v1/chat/completions` has no
session ID (<https://commandcode.ai/docs/provider#session-id>).

- Every completion request to `commandcode.ai` or a subdomain carries
  `CommandCode-Session-Id`, 1 to 256 printable ASCII characters, one stable
  value per conversation. Kepler sends the chat's id: replies, other versions,
  Continue, tool rounds, summaries and "Text me first" of one chat share it. A
  fork is a new chat and has its own.
- "Test connection" has no chat and sends a random value.
- The host of the actual request decides, so no other provider ever sees the
  header, redirects included.

```go
// Before
Active(ctx context.Context, userID int64) (external.ReplyModel, error)
// After
Active(ctx context.Context, userID int64, sessionID string) (external.ReplyModel, error)
type LLMConnection struct { BaseURL, APIKey, Model, SessionID string }
func WithSessionID(next http.RoundTripper, sessionID string) http.RoundTripper // adds the header for Command Code only.
```

Verification: unit tests for the host rule and the value; a live test that
reply, summary and silence message pass the chat's id; one real reply by the
owner after the deploy.
