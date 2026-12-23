# LLM Settings in the Database

| | |
|---|---|
| **Version** | 1.4 |
| **Status** | Implemented |
| **Date Created** | 2026-12-19 |
| **Last Updated** | 2026-12-23 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-19 | Per-user LLM profiles replace `LLM_*` / `GLOBAL_PROMPT` env vars |
| 1.1 | 2026-12-23 | New section "Command Code Session ID": the provider refuses requests without one since 2026-12-23 00:00 UTC |
| 1.2 | 2026-12-23 | Owner request. New section "Remaining Balance": the proxy screen shows what is left at Command Code, DeepSeek and OpenRouter |
| 1.3 | 2026-12-23 | "Remaining Balance": results recorded |
| 1.4 | 2026-12-23 | Owner request. "Remaining Balance": a Monthly bar for Command Code, from `/alpha/usage/summary` since the start of the billing period; plan names lose their `-v1` suffix; the real answer is no longer `UNVERIFIED` |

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

## Remaining Balance

The proxy screen (Settings and Chat settings → Proxy) shows what is left on the
selected saved proxy. Loaded when the proxy is opened, and by a refresh button.

| Provider (exact host, https) | Request | Shown |
|---|---|---|
| `api.commandcode.ai` | `GET /alpha/whoami`, `/alpha/billing/credits`, `/alpha/billing/subscriptions`, `/alpha/usage/summary?since=<period start>` | Credits left (monthly + purchased + free, USD), plan, renewal date, 5-hour, weekly and monthly use with reset time |
| `api.deepseek.com` | `GET /user/balance` | Balance and its currency |
| `openrouter.ai` | `GET /api/v1/key` | Key limit left, or the spend of a key without a limit |
| anything else | none | "This provider does not share a balance." |

- The Command Code endpoints are the ones its own CLI `/usage` reads. They are
  **not documented** and can change; a failure shows a quiet line and never
  affects chats.
- The key is sent only to the host it is saved for, through
  `NewSafeHTTPClient`; the browser gets numbers only. Nothing is stored.

```go
// service/external/llm_balance_service.go (new: llm_service.go owns completions and the model list)
type LLMBalance struct { Supported bool; Plan, Currency string; Remaining, Spent *float64; RenewsAt *time.Time; Windows []LLMBalanceWindow }
type LLMBalanceWindow struct { Name string; Used, Limit float64; ResetsAt *time.Time }
func (service *LLMService) Balance(ctx, connection LLMConnection) (LLMBalance, error)
func FetchBalance(ctx, client *http.Client, connection LLMConnection) (LLMBalance, error)
// service/llmprofile/llm_profile_connection_service.go
func (service *LLMProfileConnectionService) Balance(ctx, userID, profileID int64) (external.LLMBalance, error)
```

Route: `GET /api/v1/llm-profiles/:id/balance`. Frontend:
`components/settings/ProxyBalance.tsx` (new; `ContextUsage` shows tokens of one
chat, not an account). No migration.

```
┌ Balance ─────────────────── ⟳ ┐
│ $63.20 left                   │
│ Pro · renews 14 Jan           │
│ 5-hour  ▓▓░░░░  $4.10 of $22  │
│         resets in 2h 10m      │
│ Weekly  ▓░░░░░  $9.00 of $55  │
└───────────────────────────────┘
```

Verification: unit tests with a fake transport for each provider, a refused
key, missing fields and other hosts; Playwright at 390 and 1440 px.

Results (1.3): unit tests pass for the three providers, an organization
account, a refused key, an unknown response shape and look-alike hosts (no
request is sent). Playwright at 390 and 1440 px: amounts, windows, refresh, a
failure and an unsupported host, in Settings and in the chat sheet. The real
Command Code answer is `UNVERIFIED` until the owner opens the screen.

Monthly (1.4): Command Code sends what is left, not the monthly total. Used is
`totalCost` since `currentPeriodStart`; the total is used plus left, which
includes purchased and free credits. No table of plan prices is kept, because
plans change. Without a period start or a summary the bar is left out. The
owner's account confirmed credits, plan and both windows on 2026-12-23.
