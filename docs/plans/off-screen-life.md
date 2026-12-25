# Off-Screen Life

| | |
|---|---|
| **Version** | 1.16 |
| 1.16 | 2026-12-25 | Bug fix from the owner's report: the notes of a new chat were in English although the story is told in Indonesian. New section "The Language of the Story"; the result of 1.15 is recorded there |
| **Status** | Done |
| **Date Created** | 2026-12-24 |
| **Last Updated** | 2026-12-25 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-24 | Initial draft, from the owner's request: people of one card act on their own while they are not in the scene, and never write first |
| 1.1 | 2026-12-24 | Owner feedback: several people may arrive together. Definition of Done: the one-at-a-time limit is gone; people may find things, meet each other off screen and come with news. New section "Improvisation". Code Shape: `News` added, every `Coming` is kept. Wireframe and Verification Plan updated |
| 1.2 | 2026-12-24 | Approved. Code Shape: `HistoryMessage` carries the whole `Scene`, so cleared notes are not replaced by older ones; the notes join the author's note message instead of adding another system message. Known limits: after the switch is turned on, the first notes are written after the next reply |
| 1.3 | 2026-12-24 | Status: Done. Verification Plan: results recorded |
| 1.4 | 2026-12-24 | Bug fix from the owner's report: people off screen replayed the card's opening, because the notes were written from the card and the newest messages only. New section "Knowing the Story"; the first notes are now written as soon as the switch is on; Clear becomes "Start over" |
| 1.5 | 2026-12-24 | "Knowing the Story": results recorded |
| 1.6 | 2026-12-24 | Bug fix from the owner's report: an earthquake shook the whole academy, but the people in its infirmary went on as before, two of them word for word. New section "Moving On" |
| 1.7 | 2026-12-24 | Bug fix from the owner's report: with everyone present, the notes were filled with two invented people, one of them the unknown culprit. New section "Nobody Invented" |
| 1.8 | 2026-12-24 | Bug fix from the owner's report: 1.6 was not enough, two people in a collapsing infirmary still did not react to the earthquake. New section "A Reaction of Their Own" |
| 1.9 | 2026-12-24 | Bug fix from the owner's report: the reactions came, but four people did the same rescue in the same corridor for three replies. New section "Life Goes On"; it replaces the story-time limit in Definition of Done |
| 1.10 | 2026-12-24 | Owner requirement: people off screen act on their own will and change with every reply, even when the user stays in one place for ten replies. New section "A Will of Their Own"; Definition of Done updated |
| 1.11 | 2026-12-24 | Owner report: the notes come so late that two or three messages pass without them. New section "In Time"; it replaces the second request of 1.9 and 1.10 in most cases |
| 1.12 | 2026-12-24 | Owner requirement: scene and off-screen notes are never later than the reply, and an event is felt in the same reply. New section "Ready With the Reply" |
| 1.13 | 2026-12-24 | "Ready With the Reply": results recorded |
| 1.14 | 2026-12-24 | Header and changelog: the title, version and row 1.12 were lost by a faulty edit in 1.13 and are restored |
| 1.15 | 2026-12-24 | Bug fix found in the production log: Command Code refused `reasoning_effort: "none"`, so every notes request was sent twice and still thought. New section "Off, Not None"; the `UNVERIFIED` times of 1.12 are measured |

## Problem Statement

A card can hold several people. While the user duels Circe, the other three do
not exist: the model writes only what is in the scene, and when Nira returns
she comes from nowhere. The owner wants them to go where they like, do what
they like, and arrive later with something behind them.

## Definition of Done

- A chat can turn on **Off-screen life** (off by default; needs Scene status).
- Everyone who matters and is not present has a note: where, doing what, what
  they just did, what they want. It moves on after every reply.
- They follow their own personality and aims, not the user. Often their
  business has nothing to do with the user.
- They know only what they saw, heard or were told.
- They have a will of their own and move on after every reply, whatever the
  user does, even ten replies at one table: what they were doing has ended, and they are
  at the next thing. "The next day" changes a lot more.
- **Nobody writes first because of this.** Someone who wants to come is marked
  as coming, and enters only in the reply to the user's next message, when it
  fits. Several may come at once, together or for different reasons.
- They improvise: they find things out, run into each other, team up or argue,
  and bring what they found with them. "Text me first" stays a separate switch, and its
  messages do not use these notes.
- The notes are hidden in the Scene drawer behind "Show", so an arrival can be
  a surprise. They can be cleared.
- Another version of a reply, a fork or a deleted message uses the notes that
  belong to that point of the story.

## Feature Description

**Writing the notes.** The scene status request gets a second part, so there is
no extra request. It also gets the card's personality and scenario (at most
16,000 characters; the owner's four-person card is about 11,700, roughly 3,000
tokens by estimate), because people cannot act in character without it. Output
grows by roughly 150 to 300 tokens.

**Using the notes.** The next reply reads the newest notes that come before it.
They are placed with the author's note, close to the end, as background the
user cannot see: do not explain them, do not list them, let them show only when
someone enters or the user goes to them.

**Improvisation.** Each note can hold news: something the person found, saw or
decided that others do not know yet. Example: Talia finds a forged report,
Damon sees who left it, they meet on the stairs, and both rush to the arena.
In the reply to the user's next message they burst in, each with a part of the
story. Rules given to the model:

- News must fit the card, the world and what already happened. It may start a
  new thread, but never decides the user's past, feelings or actions.
- News is kept until it is told in the scene, then it is dropped.
- People who are together off screen agree about where they are and what
  happened between them.
- Coming needs a reason. Most of the time most people have none, so a crowd
  stays an event and not a habit. There is no fixed number or timer.

**Considered and rejected**

- *One model call per person.* The most independent, but four times the
  requests per reply, and the notes would contradict each other.
- *Real-time progress while the user is away.* Costs tokens when nobody reads,
  and story time does not follow the clock.

**Known limits.** If the user answers before the notes are finished, that reply
uses the older notes and the next notes catch up (up to 6 messages). A wrong
note can steer the story; Clear and the switch are the way out. Prompt preview
shows the exact prompt, so it shows the notes too.

## Impacted Files

- [NEW] `backend/migrations/013_off_screen_life.sql`: `chats.off_screen boolean
  NOT NULL DEFAULT false`. Reuse check: `scene_status` cannot carry it, because
  the status alone must stay possible. The notes need no column; they are part
  of `chat_messages.scene`.
- [MODIFY] `model/chat.go`, `model/chat_message_columns.go` (`Scene.OffScreen`).
- [MODIFY] `agent/instructions.go` (`OffScreenPrompt`, `OffScreenGuidance`),
  `agent/scene_service.go` (request, parsing), `agent/prompt_service.go`
  (placing the notes; the only place that decides prompt order).
- [MODIFY] `chat/chat_scene_service.go` (card text, `ClearOffScreen`),
  `chat/chat_prompt_service.go`, `chat/chat_nudge_service.go`,
  `chat/chat_settings_service.go` and its request, `handlers/chat/scenes.go`,
  `router.go`.
- [MODIFY] `SceneStatus.tsx`, `ChatSettingsSheet.tsx`, `ChatRoom.tsx`,
  `http/client.ts`, `http/types.ts`. No new frontend files.

## Code Shape

```go
// New
type OffScreenPerson struct { Name, Place, Doing, Recent, News, Goal string; Coming bool }

// Before
type Scene struct { Place, Time, Mood string; People []ScenePerson; Suggestions []string }
// After
type Scene struct { Place, Time, Mood string; People []ScenePerson; Suggestions []string; OffScreen []OffScreenPerson }

// Before
type SceneRequest struct { Previous *model.Scene; Messages []model.ChatMessage; CharName, UserName string }
// After: Definition is empty when off-screen life is off, and then nothing about it is asked
type SceneRequest struct { Previous *model.Scene; Messages []model.ChatMessage; CharName, UserName, Definition string }

// Before
type HistoryMessage struct { Role, Content string; Images []string }
// After: filled only when the switch is on
type HistoryMessage struct { Role, Content string; Images []string; Scene *model.Scene }

func offScreenText(history []HistoryMessage) string // newest notes in the history given to Build
func (service *ChatSceneService) ClearOffScreen(ctx, userID int64, chatID string) (model.ChatMessage, error)
```

`Build` takes the notes from the history it is given. Regenerate already removes
the reply being replaced, so it sees the notes from before that reply.

Parsing: at most 5 people, each field clipped to 120 characters, the user's
persona and anyone present are dropped, every `coming` is kept.

Call flow: message → `Prompt.Load` → `Build` (notes near the end) → reply →
`POST /chats/:id/scene` → status + new notes stored on that version.

Deleted: nothing.

## UI/UX Changes (Lo-Fi)

```
┌──────────── ──── ─────────────┐
│ Scene                       ✕ │
│ Duel arena                    │
│ Afternoon · Heated            │
│ Circe                         │
│ raising her staff · excited   │
│                               │
│ Off screen · 3         [Show] │
└───────────────────────────────┘
        after Show:
│ Off screen · 3  [Clear][Hide] │
│ Damon · roof                  │
│ watching the duel             │
│ just: left class early        │
│ news: hidden until told       │
│ wants: to see how you fight   │
```

Who is coming is not marked, even after Show; news shows only as "has news". Settings → Generation, under
Scene status: switch **Off-screen life**, disabled while Scene status is off.

## Flowchart

```
you send ─► reply written with the notes ─► someone coming and it fits? ─yes─► enters in this reply
                     │                                              └─no─► stays away
                     ▼
        status + notes move on ─► wait (nobody writes)
```

## Verification Plan

- Unit (`Build`): newest notes placed near the end; none without the switch;
  Regenerate uses the earlier notes; notes count towards the budget. Unit
  (`ParseScene`): limits, two people coming together, present people and the persona dropped.
- Live (local Postgres, fake provider): one request for both; the card text is
  sent only with the switch on; versions, fork and delete; Clear; a "Text me
  first" message carries no notes and marks nobody as arrived.
- Live: two people coming are both in the next prompt with their news.
- Playwright 390 / 1440: hidden by default, Show, Clear, the switch and its
  disabled state.
- Quality with a real model is `UNVERIFIED`; judged with the owner in the
  four-person chat, together with the real token cost.
- Migration 013 on the Neon test branch, then on main after approval.

### Results (1.3)

- The whole Go suite passes, with new tests for placing the notes, earlier
  notes on Regenerate, cleared notes, two people coming together, one request
  for both parts, the card sent only with the switch on, and "Text me first"
  without notes.
- Playwright 390 / 1440, no page errors: the switch needs Scene status; notes
  hidden until Show; news not revealed; Clear keeps the status; no message
  appears without the user writing; notes return after the next reply.
- Migration 013 ran on the Neon test branch and on main.
- Still `UNVERIFIED`: how well a real model plays it, and the token cost.

## Knowing the Story (1.4)

Before 1.4 the request held the card, the previous status and at most 6
messages. In a chat of 91 messages the model could not know what had happened,
so it started from the card's scenario.

- `Scene.Story`: what has happened so far that matters to each main person
  (deeds, injuries, relationships, promises, secrets, who knows what), at most
  150 words. It is rewritten with every status and carried on. It is not shown
  and not sent to the storyteller, who has the chat itself.
- No story yet (first time, after "Start over", or notes from before 1.4): the
  request holds everything the chat still has in full, newest first up to half
  of the context length, and older notes are ignored.
- Afterwards: the last 20 messages, or all since the last status if more.
- "Start over" clears the notes and the story of every reply in the chat.
- Always: story so far, chapters and facts from the chat's memory.
- The instruction says that the card's scenario is the past.
- A newest reply whose status has no story yet is described again when the chat
  is open, so turning the switch on is enough.

Cost: the first request is about as large as a normal reply. Later ones hold 20
messages instead of 2.

```go
type Scene struct { /* … */ Story string }
type SceneRequest struct { Previous *model.Scene; Messages []model.ChatMessage; CharName, UserName, Definition, Memory string }
func (service *ChatSceneService) storyMessages(chat, messages, previous) []model.ChatMessage
```

Verification: live tests for the first full read, the budget, carrying the
story on, ignoring old notes and "Start over"; Playwright for turning the
switch on in a running chat.

Results (1.5): all of the above pass, with the whole Go suite and Playwright at
390 and 1440 px. Notes from before 1.4 are rewritten once when the chat is
opened. If a model leaves the story out, the full read is tried again with the
next status or the next time the chat is opened. Quality with a real model is
`UNVERIFIED`.

## Moving On (1.6)

Seen in production: the story was right, but the model copied `doing` from the
previous status, so nobody off screen felt an earthquake in their own building.

- The previous status is sent with each person's old `doing` moved to `recent`
  and `doing` left empty, so there is nothing to copy.
- The answer starts with `reaches`: what in the newest messages can be felt,
  heard or seen elsewhere, and where. It is read by nobody; it makes the model
  decide this before it writes the people. It is not stored.
- Everyone within reach reacts at once: they flee, shelter, help, are hurt, go
  to look. Nobody keeps to an old task in a place that is no longer safe.
- Rooms and yards of one building or campus are close: people there share its
  events, hear shouting and can arrive quickly.
- What the messages show of an off-screen person wins over the old note.
- The storyteller is told the same: an event that reaches people off screen
  happens to them too.

Verification: a live test for the moved `doing`; the effect on a real model is
`UNVERIFIED` until the owner tries the same scene.

## Nobody Invented (1.7)

Seen in production: all five people of the story were in the scene, so the
model made up two others: a headmaster nobody had mentioned, and the person
behind the attack, with a hideout, a plan and knowledge of the scene. The rule
"include others who matter" allowed it, and the notes would have decided the
story's open question for the owner.

- Only people the card, the memory, the messages or the story so far name, or
  who took part in a scene, get a note. An empty list is a normal answer.
- An unknown culprit or a presence someone only suspects stays unknown.
- The code checks it too (`knownPeople` in `scene_service.go`): the whole name,
  or its first word with the same capitals, must occur in the card, the memory,
  the messages or the previous story. Others are dropped, from the answer and
  from the previous notes. A role written differently from the text is dropped
  as well, which is the safer mistake.
- When nobody is off screen the drawer says so, instead of hiding the section.

New: `knownPeople(people, sources)` returns the people named in the sources.
Checked for reuse: `samePerson` compares two names, not a name with a text.

Verification: `TestOffScreen_DropsPeopleTheStoryNeverNamed` passed, and so did
the drawer at 390 px. Obedience of a real model is only partly testable; the
code check does not depend on it.

## A Reaction of Their Own (1.8)

Seen in production after 1.6 and 1.7: the roof of the infirmary was coming
down, one note said so under `news`, and still both people there went on with
what they did before. The rule was one line among many, far from the messages,
and nothing in the answer showed whether it was followed.

- Every person gets a field `reaction`, written before `doing`: what the event
  does to the place they are in and what they do about it at once. Empty only
  when nothing reaches them.
- `reaction` is stored, shown first in the drawer and given to the storyteller,
  so it counts even when `doing` stays close to the old task.
- With the next status an old `reaction` moves to `recent`, in place of `doing`:
  what happened is remembered but cannot be copied.
- A short reminder follows the messages, at the very end of the request, where
  a small model is least likely to lose it.
- A line of dialogue that says someone is still at a task does not excuse them
  from reacting: they do it under the new conditions.

`chat_messages.scene` is `jsonb`, so there is no migration. Older notes have no
`reaction` and look as before.

Verification: a live test that the field is stored, reaches the next prompt and
moves to `recent`, and that the reminder closes the request. How well the owner's
model fills it is `UNVERIFIED` until the next reply in that chat.

## Life Goes On (1.9)

Seen in production over three replies: Talia, Circe, Damon and Aurelia held up
the same ceiling in the same corridor, with nearly the same words. Two of our
own rules caused it. "Move them only as far as story time has passed" told the
model to change little after a short exchange. "The notes follow the messages"
made it describe an old corridor scene again, because that scene was still
among the last twenty messages.

- The story-time limit is gone. With every reply, what each person was doing
  has **ended**: `recent` says how (it worked, failed, was cut short) and
  `place` and `doing` are what came next. A goal that is reached or lost is
  replaced. People who were together may part.
- The request separates **earlier messages** (over, never described again)
  from **new messages** (since the previous status). The first notes start
  where the messages last showed each person and move on from there.
- The code counts it: `stayed` is how many notes in a row someone has been in
  the same place (more than half of the words of the shorter place agree).
  - From the second note in one place, the closing reminder names them: it is
    over there, they go somewhere else; only someone who cannot leave stays,
    and then something new happens to them.
  - The answer is asked for once more when someone in the same place does the
    same thing as in the previous note (compared by words, like places), or is
    there for the third note in a row. A prisoner who does something new costs
    a second request only every third reply. The second answer is used if
    readable, and there is never a third.
- Coming to the user is no longer "most of the time nobody": people come when
  their goal or news leads there.

New: `mostlySame(first, second)`, `lingering(people)` and `stuckPeople(scene, previous)` in `scene_service.go`.
Checked for reuse: `samePerson` compares names by prefix, which misses
"UKS corridor" and "corridor of the UKS". No table or migration: `stayed` is in
the `jsonb` scene and is not sent to the storyteller or shown.

Verification: live tests for the split, the named reminder, the second request
and its limit. The quality of what the owner's model invents is `UNVERIFIED`.

## A Will of Their Own (1.10)

1.9 asked a second time when a note repeated itself, but then used whatever
came back. The owner requires that nobody is ever stuck.

- Every person has a `next`: what they mean to do after this, written by the
  model together with the note. The next note carries it out, or something
  gets in its way. This is what gives them a direction without the user.
- A note is refused when its `doing` is empty or mostly the same as the
  previous `doing` or `recent`, in the same place or another, and, as in 1.9,
  on the third note in one place.
- A person who was off screen and is in neither list is asked about as well.
  Left out twice means dead or gone for good, and is accepted.
- **When the second answer still repeats itself, the code moves the person on**
  (`moveOn`): the old `doing` becomes `recent`, the old `next` becomes `doing`,
  and the place is left open. No text is written in Go.
- The prompt says that a quiet scene is no reason for a quiet life.
- Someone in the previous status counts as known (1.7). Before, a person last
  named more than twenty messages ago was dropped as invented; the ten-reply
  test found this.
- The drawer shows `next` as "Next: ...", behind "Show" as before.

Limit: a model that returns the same words every time alternates between its
two texts. The code can force change, not imagination.

Verification: a live test of ten replies in one place with a model that always
gives the same answer, and one that forgets a person.

## In Time (1.11)

Measured in production: about 56 seconds from a saved reply to its notes. Over
31 background calls, 28,145 of 51,028 output tokens were thinking.

- **No thinking for the scene status.** DeepSeek thinks unless told not to;
  `reasoning_effort: "none"` turns it off
  (<https://api-docs.deepseek.com/api/create-chat-completion.md>). It is sent
  only when the model name contains "deepseek" (on OpenRouter as
  `reasoning.effort`). A provider that refuses it with 400 or 422 is asked
  again without it, by the existing retry in `generateMemory`. The answer still
  works things out in its first fields. Whether Command Code passes the option
  on is `UNVERIFIED`; `chats.memory_usage.reasoning` shows it.
- **Rarely a second request.** When someone repeats themselves and has a
  `next`, the code moves them on at once. The model is asked again only when
  there is no `next` to use. The third note in one place no longer costs a
  request; the reminder that names them stays.
- **Left out once** no longer costs a request either: the person goes on with
  their `next` (`missed` marks it). Left out twice in a row, they are gone.
- **A late answer is kept.** It was thrown away when the user had already sent
  another message. Now it is stored on the reply it describes, as long as that
  reply still has the same text and version, and the next prompt uses it.
- Closing the page or locking the phone no longer cancels the request (limit:
  two minutes).

Verification: live tests for the option and its fallback, the late answer, and
a repeated or missing person without a second request. The time in production is
`UNVERIFIED` until the owner's next replies.

## Ready With the Reply (1.12)

The notes were a request of their own after the reply. The owner requires that
a finished reply already has its scene and notes, and that nobody feels an
event one message late.

```
POST messages ── save the user's message
  ├─ reply: streamed as before ─────────────── text ends ─ saved ─┐
  └─ notes: WriteScene on the chat up to the user's message ──────┤
                                       SettleScene (short) ◄──────┘
                                       stored ─► `done` with the scene
```

- **Begin.** With the reply, the off-screen notes are written from everything up
  to the user's message. "An earthquake hits the academy" reaches them here.
- **Settle.** When the text has ended and is saved, one short request reads the
  reply: place, time, mood, people, suggestions, and `changes`, only for
  people whom something in this reply reaches, whom it shows, or who left the
  scene in it. What the reply says wins over the note.
- `done` is sent after that, with the scene in the message. While it is being
  written the text is already on screen and the header says "updating the
  scene…" (new SSE event `written`).
- The reply is saved before, so nothing can cost its text. If the scene is not
  there after 45 seconds, or a request fails, `done` is sent without it, and
  the existing `POST /chats/:id/scene` writes it as before. The same route
  still serves "Text me first" and a chat whose switch was just turned on.
- Stop while the scene is being written keeps the whole reply (existing guard
  in `ChatTurnService.Stop`); the scene then comes from the route above.
- The story digest lags by one reply: it is given the last described reply as
  "not in the story yet" (`SceneRequest.Told`).
- Cost: the short request is extra; the long one now runs while the reply is
  written. Expected wait after the text: 3 to 5 seconds, `UNVERIFIED`.

New: `agent/scene_settle_service.go` (`SettleScene`), `chat/chat_scene_turn_service.go`
(`Begin`, `Finish`), `ReplyEvents.OnWritten`. Checked for reuse: `WriteScene`
writes the notes unchanged; it cannot settle them, because it would write
everybody again. No migration.

**Considered and rejected:** a hidden block at the end of the reply. It can leak
into the text and is lost on Stop. Notes before the reply: the first word would
come ten seconds later.

Verification: live tests with a streaming provider: the notes request starts
before the text ends, one `done` carries scene, notes and changes, a failed
notes request still delivers the reply, another version starts from the same
notes. Browser: no "updating…" after a reply, quick sending keeps every scene.

Results: all of the above passed at 390 and 1440 px with a stand-in model. Three
messages in a row, each sent the moment the last reply was done, kept all their
scenes without a call to `POST /scene`; Stop while the scene was being written
kept the full reply once.

## Off, Not None (1.15)

Production log: `provider answered 400: Invalid option: expected one of
"off"|"low"|"medium"|"high"|"xhigh"|"max"`, followed by the existing retry
without the option. The model kept thinking (9,472 of 12,562 output tokens in
six calls).

- Command Code spells it `off`; DeepSeek itself and OpenRouter spell it `none`.
  `ReplyModel.ThinkingOff` holds the word for the provider, empty when there is
  none. It replaces `ThinksByDefault`.
- `deepseek-v4-flash-fast` at Command Code refuses `off` as well
  (<https://github.com/magpie-community/plugins/issues/334>) and gets nothing.

Measured in production with 1.12, still thinking and with the refused request:
the scene was ready 6.5 seconds after the text for a new reply and 15.7 seconds
for another version. The time without thinking is `UNVERIFIED` until the
owner's next reply.

Verification: a unit test of the word per provider and model; the live test of
the fallback stays.

## The Language of the Story (1.16)

Seen in production: card and opening in English, the user's message and the
reply in Indonesian. The rule "write in the same language as the messages" left
the model a choice, and for the first notes it had one short Indonesian line
against a long English card and opening. The story digest came out in English
too and would have kept the next notes in English.

- The request ends with a sample of the language to write in: the newest reply
  that answers the user, because it follows the owner's own prompt; before the
  first one, the user's last message. The opening is never the sample.
- Everything is written in that language, and what is carried over from the
  previous status is translated, so a chat with English notes repairs itself
  with the next reply.
- The same holds for the short request after the reply, where the newest reply
  is the sample.
- `Finish` logs how long the scene took after the text (`scene_ms`), so the
  wait can be read from the log instead of being estimated.

New: `languageSample(messages)` in `scene_service.go`, `LanguageReminder` in
`instructions.go`. Limit: when the user writes the first message in another
language than their prompt asks for, the first notes follow the message; the
second ones follow the reply.

Result of 1.15: seven requests in production with no thinking tokens, none
refused.

Verification: live tests that the sample is the user's message before the first
reply and the reply afterwards, never the opening.
