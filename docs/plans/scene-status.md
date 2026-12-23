# Scene Status

| | |
|---|---|
| **Version** | 1.5 |
| **Status** | Done |
| **Date Created** | 2026-12-23 |
| **Last Updated** | 2026-12-23 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-23 | Initial draft, from the owner's request; one character card can hold several people |
| 1.1 | 2026-12-23 | Approved. Impacted Files: `chat_messages.scene` is nullable (NULL = no status). Code Shape: `Scene` is a pointer; editing a reply keeps its status, only Continue clears it; the status is also written when a chat whose newest reply has none is opened, which covers "Text me first" and turning the switch on |
| 1.2 | 2026-12-23 | Status: Done. Verification Plan: results recorded |
| 1.3 | 2026-12-23 | Owner report. Definition of Done: the line shows that it is being updated; "How it is made": every message since the last status is sent (at most 6), so a move is not missed when the user answers before a status is finished. Accuracy confirmed on a four-person card by the owner's screenshot |
| 1.4 | 2026-12-23 | Approved by the owner: three reply suggestions come with the status. New section "Reply Suggestions" |
| 1.5 | 2026-12-23 | "Reply Suggestions": results recorded |

## Problem Statement

In a long story it is easy to lose where everyone is. The original design showed
a line such as "Café in the rain · today", but it was sample text and the app
never had the feature. One card can also play four people, so a status that
belongs to "the character" would be wrong.

## Definition of Done

- A chat can turn on **Scene status** (off by default, because it costs tokens).
- After a reply the header shows place, time and how many people are present;
  a tap opens a drawer with the mood and one row per person.
- People are whoever the story says is present, by the name the story uses, at
  most 6. Someone who left disappears. The user's persona is not listed.
- The status belongs to one version of one reply: another version, deleting
  messages and a fork show the status that fits, with no extra call.
- While a reply or its status is being written the line is dimmed and says
  "updating…"; before the first status it says "Reading the scene…".
- A failure is silent in the chat: the previous status stays. It never delays
  or changes a reply.
- Written in the language of the chat. Unknown fields stay empty; nothing is
  invented.

## Feature Description

**What is shown**

| Field | Example |
|---|---|
| Place | Lumeire Academy, west arcade |
| Time | Night, raining |
| Mood | Tense |
| Each person: name, doing or condition, feeling | Nira Grey · sitting, holding her arm · afraid but relieved |

**How it is made.** A separate small request after the reply, as summaries are.
It gets the previous status and the messages since it (usually the newest user
message and reply, at most 6), not the whole chat: about 1,500 input tokens (estimate) against the 20,000 to 30,000 of
a reply, plus about 200 output tokens and whatever the model thinks.

**Considered and rejected**

- *The reply ends with a hidden status block.* No second request, but the block
  can leak while streaming, is lost on Stop or a cut-off reply, and gives the
  storyteller a second job in every message.
- *One status per character card.* Fails for a card with several people.

**Not in this version:** sending the status back to the model, editing it by
hand, relationship points, inventory. The first is worth deciding after the
owner has seen how accurate the status is.

## Impacted Files

- [NEW] `backend/migrations/012_scene_status.sql`: `chats.scene_status boolean
  NOT NULL DEFAULT false`; `chat_messages.scene jsonb` (NULL: no status).
  Reuse check: `memory_entries` is per chat and fed to the model; a status
  belongs to a reply version and must follow swipes, deletes and forks, which
  the message row already does.
- [NEW] `backend/src/service/agent/scene_service.go`: request text, parsing.
  Reuse check: `memory_service.go` owns summaries; its `generateMemory` (limit,
  retry) is reused.
- [NEW] `backend/src/service/chat/chat_scene_service.go`: when, and storing.
  Reuse check: `chat_turn_service.go` saves replies only.
- [MODIFY] `agent/instructions.go` (`ScenePrompt`), `model/chat.go`,
  `model/chat_message.go`, `model/chat_message_columns.go` (`Scene`,
  `Swipe.Scene`), `chat_settings_service.go` and its request, `chat/index.go`,
  `handlers/chat/`, `router.go`, repository update columns if listed.
- [NEW] `frontend/components/chat/SceneStatus.tsx`: header line and drawer, on
  `ChatDrawer`. Reuse check: `ContextUsage.tsx` is about tokens.
- [MODIFY] `ChatRoom.tsx`, `ChatSettingsSheet.tsx`, `ContextUsage.tsx` (the
  "summary calls" label becomes "background calls"), `http/client.ts`,
  `http/types.ts`.

## Code Shape

New:

```go
type ScenePerson struct { Name, State, Feeling string }
type Scene struct { Place, Time, Mood string; People []ScenePerson }

func WriteScene(ctx, replyModel external.ReplyModel, request SceneRequest) (model.Scene, model.TokenUsage, error)
func ParseScene(text string) (model.Scene, bool) // false for broken JSON; clips lengths and people

func (service *ChatSceneService) Refresh(ctx, userID int64, chatID string) (model.ChatMessage, error)
```

Before/After:

```go
// Before
type Swipe struct { Content, Reasoning string; Truncated bool; Tools ToolActivities; Usage TokenUsage }
// After
type Swipe struct { Content, Reasoning string; Truncated bool; Tools ToolActivities; Usage TokenUsage; Scene *Scene }
// Current, Select and SetCurrent copy Scene. Continue clears it, so it is written again; Edit keeps it.
```

Call flow: `done` → `ChatRoom` → `POST /chats/:id/scene` → `Refresh`: on? last
message a reply without a scene? → `WriteScene` → lock the chat, store only if
that reply's text and version are unchanged → the message.

Usage is added to `chats.memory_usage`, so the chat's totals stay complete.
A failed refresh is repeated only by the next reply or the next time the chat
is opened.

Deleted: nothing.

## UI/UX Changes (Lo-Fi)

```
┌───────────────────────────────┐
│ ‹ (N) Nira Grey    7 memories ≡│
│ ▓▓▓░░░░░░░░░░  22K / 128K · 17%│
│ Lumeire, west arcade · night · 3 › │  ← tap
├───────────────────────────────┤

┌──────────── ──── ─────────────┐
│ Scene                       ✕ │
│ Lumeire Academy, west arcade  │
│ Night, raining · Tense        │
│                               │
│ Nira Grey                     │
│ sitting, holding her arm      │
│ afraid but relieved           │
│ Talia Circe                   │
│ standing between them         │
│ furious                       │
└───────────────────────────────┘
```

Off, or before the first status: no line. While it is written the old line stays.
Settings → Generation: switch **Scene status**, "One small extra request after
every reply."

## Flowchart

```
reply saved ─► scene status on? ─no─► end
                    │yes
                    ▼
     previous status + newest exchange ─► model ─► readable? ─no─► keep the old line
                                                      │yes
                                                      ▼
                                 reply unchanged? ─no─► drop it
                                                      │yes
                                                      ▼
                                             store on that version
```

## Verification Plan

- Unit: `ParseScene` with valid, fenced, broken and oversized answers, empty
  fields, more than 6 people; `Current`/`Select`/`SetCurrent` carry the scene.
- Live (local Postgres, fake provider): off makes no request; four people from
  one card; a person who leaves is gone; swipe, delete and fork show the right
  status without a request; a reply changed meanwhile is not overwritten; a
  provider error leaves the reply and the old status.
- Playwright 390 / 1440: line, drawer, switch, long names, no line when off.
- Accuracy and real token cost with `gemini-3.8-flash`: `UNVERIFIED`; checked in
  one of the owner's chats after the deploy.
- Migration 012 runs on the Neon test branch, then on main after approval.

### Results (1.2)

- Unit and live tests listed above pass, with the whole Go suite.
- Playwright 390 / 1440, no page errors: no line and no request when off; one
  request per reply and none after a reload; the old line stays while a new one
  is written and after a failure; the drawer lists four people from one card.
- Migration 012 ran on the Neon test branch and on main.
- Still `UNVERIFIED`: accuracy and token cost with a real model.

### Quick moves (1.3)

A status that finishes after the user has already sent the next message is
dropped, because it no longer describes the newest reply. Before 1.3 the next
request then saw only the newest exchange: library → car park (status dropped)
→ "she gets in" kept "library". Now it reads all messages since the last stored
status. Several places inside one reply give the place at its end.

Checked (1.3): a live test for the skipped move; Playwright at 390 and 1440 px
for "Reading the scene…", "updating…" during and after a reply, a second
message sent before the status was finished, and the old line after a failure.

## Reply Suggestions (1.4)

The design has chips such as "*sits by the window*" above the text box. They
come from the scene status request, so they add output tokens but no request.

- Up to 3, for the newest reply only, written as the user's own next message:
  their language and way of speaking, actions in asterisks, each different.
- A tap puts the text in the box, after what is already typed, and never sends.
- No chips while a reply is written, when Scene status is off, or when the
  model gives none. Old statuses have none.
- Stored with the status (`Scene.Suggestions`), so versions and forks keep
  theirs. The previous status is sent to the model without them.

```go
type Scene struct { Place, Time, Mood string; People []ScenePerson; Suggestions []string }
```

```tsx
interface ComposerProps { /* … */ suggestions: string[] }
function addSuggestion(text: string) // appends to the draft and focuses the box
```

```
(*sits by the window*) (Tell me about this place) (Read …
( * ) [ Reply to Mira…            ] ( ↑ )
```

Verification: unit tests for limits and for a status that has only suggestions;
a live test that they are stored and not sent back; Playwright at 390 and
1440 px for showing, tapping with an empty and a started draft, and hiding.

Results (1.4): all of the above pass. The chat stays scrolled to the end when
the chips appear. Quality with a real model is `UNVERIFIED` until the owner
tries it.
