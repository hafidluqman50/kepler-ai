# LLM Settings in the Database

| | |
|---|---|
| **Version** | 1.0 |
| **Status** | Implemented |
| **Date Created** | 2026-12-19 |
| **Last Updated** | 2026-12-19 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-19 | Per-user LLM profiles replace `LLM_*` / `GLOBAL_PROMPT` env vars |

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
