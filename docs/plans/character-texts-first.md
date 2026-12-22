# Character Texts First

| | |
|---|---|
| **Version** | 1.5 |
| **Status** | Phase 1 approved 2026-12-22 (default Off), live 2026-12-22 (migration 011 on Neon main); half-hourly schedule through GitHub Actions running; phase 2 not started |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan from the owner's idea: after a long silence the character writes first, continuing the scene that was left hanging |
| 1.1 | 2026-12-22 | Review fixes. Definition of Done: one attempt per silence even when the model call fails, a message is discarded if the user replied meanwhile, push endpoints go through `SafeHTTPClient`. Regenerate keeps the silence note. Reasoning and web tools are off for these messages. Feature split into two phases so phase 1 ships without new dependencies |
| 1.2 | 2026-12-22 | Owner approved phase 1. From reading the code. Impacted Files and Code Shape: `chat_messages.silence_hours` replaces the `nudge` flag, so another version reuses the same silence without a second lookup. Definition of Done: silence counts from the chat's last activity; the cap is 1000 tokens because some models think even with reasoning off; the note is a user-role message because several providers reject or hoist a trailing system message; unread covers only these messages, so existing chats do not all get a dot; an open tab reloads the chat when it becomes visible again |
| 1.3 | 2026-12-22 | Header: status. Impacted Files: `frontend/components/chat/UnreadDot.tsx` added, the dot is shared by three lists. Verification Plan: results recorded |
| 1.4 | 2026-12-22 | Owner asked for a tighter schedule. Header: status. Definition of Done and Feature Description: hourly GitHub Actions run, Vercel crons become the backup. Impacted Files: `.github/workflows/nudges.yml`, settings hint. Verification Plan: first hourly run |
| 1.5 | 2026-12-22 | Owner asked for more accurate timing and read the hint as two checks a day. Header: status, the owner's manual run returned 200. Definition of Done: every 30 minutes, day and night, because nothing makes a sound before phase 2; quiet hours belong to the notification instead. Feature Description and Impacted Files: schedule wording, settings hint. Not more often than 30 minutes: each run wakes the Neon compute |

## Problem Statement

1. When the user stops replying, the story stops. The owner wants the
   character to react to being left hanging, in the scene as it was: left in
   the middle of a fight, for example, it shouts at the user for just
   standing there.
2. Nothing in Kepler runs without a user request today, and nothing tells the
   user that something new is waiting.

## Definition of Done

### Phase 1: the message

- **Per-chat setting** "Text me first" in Chat settings → Generation: Off
  (default), after 6 hours, after 1 day, after 3 days. Off by default because
  it spends the user's own tokens while they are away.
- A chat qualifies when the setting is on, the last message is the
  character's, the user has written at least one message, and the chat has had
  no activity (message, edit, new version, settings change) for longer than
  the setting.
- **Content** is written by the user's active model from the same prompt as a
  normal reply (definition, persona, memory, lore, history) plus one format
  note: the user has been silent for about N; write the character's next
  short message reacting to that silence, in the mood and place of the last
  scene, in the chat's language, 1 to 3 sentences; do not act for the user,
  skip time, resolve the scene, or mention being an AI or an app. No reply
  text is hardcoded.
- **At most one per silence.** After it, the character waits until the user
  writes. A failed attempt (bad key, provider down) is logged and not retried
  until the user writes again, so a broken proxy is not called repeatedly.
- If the user writes or deletes messages while it is being generated, the
  result is discarded.
- It is a normal message: versions, edit, delete, memory and totals work.
  "Write another version" on it uses the same note. A small label shows
  "While you were away".
- Limits: at most 1000 output tokens (the note keeps it to 1 to 3 sentences),
  reasoning and web tools off, 55 seconds per message.
- **Schedule**: every 30 minutes, day and night, through GitHub Actions.
  Quiet hours are part of the phase 2 notification. A message comes at the first run after the chosen
  silence. The four daily Vercel crons (09:00, 13:00, 19:00, 22:00 WIB, each at
  any minute of its hour) stay as a backup; the claim on `nudged_for` keeps
  overlapping runs from writing twice.
- **Unread**: the chat card, the character row in My chats and the chat list
  show a dot until the chat is opened; the chat moves to the top of the list.
  Only these messages count as unread. A tab left open reloads the chat when it
  becomes visible again.

### Phase 2: the notification

- Quiet hours: no notification at night; the message itself is still written.
- "Turn on notifications" beside the setting. Chrome, Edge, Firefox and Safari
  on desktop, Chrome on Android; on iPhone only when Kepler was added to the
  Home Screen, and the button says so there.
- The notification shows the character's name, avatar and the first line, and
  opens the chat. "Hide message text" shows only the name.
- Expired subscriptions are deleted when the push service returns 404 or 410.
- Signing out removes this browser's subscription.

## Feature Description

Vercel's free plan runs each cron once a day but allows many per project, so
`backend/vercel.json` lists four daily crons that call one route. The route
accepts only `Authorization: Bearer $CRON_SECRET`. Each run takes up to 10
chats, oldest silence first, 3 at a time, and stops picking up new ones after
240 of the 300 allowed seconds; the rest wait for the next run.

The half-hourly run is a GitHub Actions workflow that calls the same route with the
repository secret `CRON_SECRET`. The repository is public, so standard runners
are free, but GitHub may start a run late and pauses schedules after 60 days
without repository activity; the Vercel crons cover both. Without the secret
the job ends with a notice instead of failing every run.

`chats.nudged_for` stores the id of the message whose silence was already
handled. A run claims a chat by setting it in one conditional `UPDATE`, so two
overlapping runs cannot both write.

## Impacted Files

- [NEW] `docs/plans/character-texts-first.md`: this plan.
- [NEW] `backend/migrations/011_character_texts_first.sql`: `chats.nudge_after_hours` SMALLINT default 0, `chats.nudged_for` BIGINT default 0, `chats.read_until` BIGINT default 0, `chat_messages.silence_hours` INT default 0 (above 0 = written after a silence). Phase 2: `012_push_subscriptions.sql`.
  - Reuse check: settings and progress marks belong on `chats` like
    `auto_memory` and `compacted_until`; no table holds devices, so
    subscriptions need one.
- [NEW] `backend/src/service/chat/nudge.go`: selecting, claiming, writing.
  - Reuse check: `generate` streams to a waiting user and always saves; this
    path has other limits and a discard rule, but reuses `promptInput`,
    `Build` and `RunReply`.
- [MODIFY] `backend/src/service/chat/prompt_builder.go`: `PromptInput.SilenceHours`, written as the last message.
- [MODIFY] `backend/src/service/chat/chat_service.go`: setting, `generate` passes the note when regenerating a nudge, `Get` marks as read.
- [MODIFY] `backend/src/model/chat.go`, `backend/src/repository/chat_repository.go`.
- [NEW] `backend/src/http/handlers/cron/handler.go`; [MODIFY] `routes/router.go`, `config`, `.env.example` (`CRON_SECRET`), `backend/vercel.json`.
- [NEW] `backend/test/service/chat/nudge_live_test.go`; [MODIFY] `prompt_builder_test.go`.
- [NEW] `frontend/components/chat/UnreadDot.tsx`: the dot, used by three lists; no badge component without text exists.
- [MODIFY] `frontend/components/chat/ChatSettingsSheet.tsx`, `ChatCard.tsx`, `ChatRow.tsx`, `app/chats/[id]/ChatRoom.tsx`, `http/types.ts`.
- Phase 2: [NEW] `service/push/`, `service/external/web_push_client.go`, `frontend/public/sw.js`, `frontend/app/manifest.ts`, `frontend/lib/push.ts`; secrets `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`.
- [NEW] `.github/workflows/nudges.yml`: the half-hourly call.
  - Reuse check: `backend/vercel.json` crons cannot run more than daily on the
    free plan; no workflow exists.
- `README.md`, `AGENTS.md` §6 (new secrets) and §7.3 (crons). Every new secret is written to Vercel and to the owner's local `backend/.env`.

## Code Shape

### New

```go
const (
    NudgeBatch = 10
    nudgeTokens = 1000
)

type NudgeReport struct { Written, Skipped, Failed int }
func (service *ChatService) SendNudges(ctx context.Context, now time.Time) (NudgeReport, error) // one cron run.
func (service *ChatService) nudge(ctx context.Context, candidate repository.NudgeCandidate) error // one chat: generate, re-check, save.
func SilenceNote(hours int) string // prompt_builder.go, format-only instruction.

func (repository *ChatRepository) NudgeCandidates(ctx context.Context, now time.Time, limit int) ([]NudgeCandidate, error)
func (repository *ChatRepository) ClaimNudge(ctx context.Context, chatID string, messageID int64) (bool, error) // one conditional UPDATE.
func (repository *ChatRepository) MarkRead(ctx context.Context, chatID string, messageID int64) error
```

### Before / After

```go
// Before
type PromptInput struct { /* … */ Continue bool; ToolsOffered bool }
// After
type PromptInput struct { /* … */ Continue bool; ToolsOffered bool; SilenceHours int } // 0 = no note
```

### Call flow (after)

```
Vercel cron → GET /api/v1/cron/nudges (Bearer CRON_SECRET)
└─ SendNudges → NudgeCandidates → ClaimNudge
   └─ nudge → promptInput → Build(SilenceHours) → RunReply
      └─ Transactions.Run: LockChat → chat unchanged since the claim? → save message (silence_hours > 0)
         └─ phase 2: push to the user's devices
```

### Deleted

Nothing.

### UNVERIFIED

1. Crons in `vercel.json` work with the Go framework preset. Resolved by a
   preview deploy and the first production run's log.
2. Phase 2: a maintained Go Web Push library, or the standard library alone,
   encrypts payloads that Chrome and Safari accept. Resolved by a test before phase 2 starts.

## UI/UX Changes (Lo-Fi)

```
Text me first
( Off ) ( 6 hours ) ( 1 day ) ( 3 days )
If you go quiet, the character writes once and waits. Uses your proxy.
```

```
Ava · While you were away
<message>
```

## Flowchart

```mermaid
flowchart TD
    A[Cron, four times a day] --> B{Setting on, silent long enough, last word is the character's?}
    B -- no --> Z[Nothing]
    B -- yes --> C{Claimed for this message already?}
    C -- yes --> Z
    C -- no --> D[Model writes 1 to 3 sentences in the scene]
    D --> E{User back meanwhile?}
    E -- yes --> F[Discard]
    E -- no --> G[Save, unread dot, notification]
    G --> H[Wait until the user writes]
```

## Verification Plan

- `nudge_live_test.go`: who qualifies (off, too soon, user wrote last, only a
  greeting), once per silence, again after the user writes, two runs at once
  write one message, provider error not retried, reply during generation
  discards it.
- `prompt_builder_test.go`: the note is last, only when `SilenceHours` > 0.
- Handler: missing or wrong secret is 401; an unset `CRON_SECRET` refuses every call.
- Go tests, `tsc`, `eslint`, `prettier`, `next build`, Playwright 390 / 1440.
- Production, after approval of migration 011: one real run on the owner's chat.

Results, 2026-12-22: all Go tests pass, live ones included; `tsc`, `eslint`,
`prettier` and `next build` pass; Playwright at 390 and 1440 px passes (setting,
one message per silence, dots, label, open tab refresh). The model was a local
fake, so the wording of a real model is checked with the production run.

Hourly schedule: run the workflow by hand once after the owner adds the
secret; it must end green with the written, skipped and failed counts.
