# Character Editor

| | |
|---|---|
| **Version** | 1.0 |
| **Status** | Implemented |
| **Date Created** | 2026-12-19 |
| **Last Updated** | 2026-12-19 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-19 | Initial draft: General/Definition editor, chat name, content rating, custom tags, example dialogs, Tavern PNG import, edit route |

## Problem Statement

The first editor had three loose steps and lacked fields creators expect
from established character platforms (reference: Janitor AI's edit page):
a chat name, a content rating, free-form tags, example dialogs, card import,
a live preview, and editing an existing character.

## Definition of Done

- One editor serves `/characters/new` and `/characters/[id]/edit`.
- Two sections, **General** and **Definition**, with a live preview card
  and a sticky footer showing total and permanent tokens.
- Backend stores `chat_name` and `content_rating`; validates tags; public
  listing hides `limitless` characters from signed-out viewers.
- Prompt uses `chat_name` for `{{char}}` when set; example dialogs split on
  `END_OF_DIALOG` / `<START>`.
- Tests updated; lint and build pass.

## Feature Description

**General**
- Image: avatar URL and cover URL, plus **Import Tavern PNG** (reads the
  `chara` text chunk of a SillyTavern / TavernAI v1–v2 card and fills the
  fields; the image itself still needs a URL until uploads exist).
- Title (name) *, Chat name (optional nickname used in chats and the prompt).
- Bio: short line on the card (`tagline`) *, and the markdown page
  description with toolbar and preview (`description_md`).
- Tags: free-form, Enter to add, letters/numbers/spaces, 3–21 characters,
  max 10; suggested genres one tap away.
- Content rating: `limited` or `limitless`, with rules shown inline.
  Characters under 18 are never allowed, whatever the rating.
- Visibility: public, definition visible.

**Definition**
- Personality * (permanent), Scenario (permanent), Initial messages 1–10
  (tabs, write/preview, reorder), Example dialogs (not permanent), Lorebook.

**Tokens**
- Permanent = personality + scenario (always in the system prompt).
- Total = permanent + greetings + example dialogs + lorebook.

## Impacted Files

- `[NEW] backend/migrations/002_character_editor_fields.sql`
- `backend/src/model/character.go`, `service/character/character_service.go`,
  `repository/character_repository.go`, `http/handlers/character/handler.go`
- `backend/src/service/chat/prompt_builder.go`, `chat_service.go`
- `backend/test/service/chat/prompt_builder_test.go`
- `[NEW] frontend/components/character/CharacterEditor.tsx` (reuse check:
  `app/characters/new/page.tsx` held the whole form inline; it becomes a thin
  wrapper so edit can share it)
- `[NEW] frontend/lib/tavern.ts`, `[NEW] frontend/app/characters/[id]/edit/page.tsx`
- `frontend/app/characters/new/page.tsx`, `app/characters/[id]/CharacterProfile.tsx`, `http/types.ts`, `http/client.ts`

## Code Shape

```go
// model.Character gains
ChatName      string `gorm:"column:chat_name"`
ContentRating string `gorm:"column:content_rating"` // "limited" | "limitless"

// repository.CharacterFilter gains
IncludeLimitless bool

// chat.PromptInput: CharName is the display/prompt name; callers pass
// chat_name when set, else name. ExampleDialogue is split by splitExamples.
func splitExamples(s string) []string
```

```ts
// frontend/lib/tavern.ts
export async function readTavernCard(file: File): Promise<TavernCard | null>
```

Call flow, save: `CharacterEditor.save` → `api.createCharacter | updateCharacter`
→ `CharacterService.Save` (validate tags, rating) → `SaveWithDefinition`.

## UI/UX Changes

Mobile: segmented General / Definisi at the top, preview card collapsible
above the form, sticky footer. Desktop (md+): left rail with sections and
the preview card, form on the right.

## Flowchart

```mermaid
flowchart TD
  A[Open editor] --> B{id?}
  B -- no --> C[Empty draft]
  B -- yes --> D[GET character] --> E[Fill draft]
  C & E --> F[Edit General / Definition]
  F --> G[Import Tavern PNG?] --> F
  F --> H[Save] --> I[Profile page]
```

## Verification Plan

- `prompt_builder_test.go`: chat name replaces `{{char}}`; example dialogs
  split on `END_OF_DIALOG`.
- Manual: import a Tavern PNG, check fields; edit and save an existing character.
