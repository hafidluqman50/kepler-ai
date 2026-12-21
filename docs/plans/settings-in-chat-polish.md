# Settings in Chat, Redirects and Visibility Check

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan from the owner's list: landing and login go to Explore, proxy and prompt management inside chat settings, profile save goes to Explore, no placeholders on Title and Short bio, and a check of Public / Show definition that found a prompt-preview leak |
| 1.1 | 2026-12-21 | Status: Done. Code Shape: the tab row in the chat sheet is `shrink-0` and scrolls the active tab into view (found at 390 px); `ProxyPanel` also takes `onChange`. Verification Plan: results recorded |
| 1.2 | 2026-12-21 | Definition of Done and Impacted Files: the owner asked for no placeholder anywhere in the character form. Removed from Tags, Personality, Scenario, greetings, Example dialogue and the image URL field in `CharacterEditor.tsx`, the script search in `ScriptPicker.tsx`, and the URL input in `ImageField.tsx` (shared, so it also loses its placeholder elsewhere) |

## Problem Statement

1. A signed-in user who opens `/` (the logo, an old bookmark, the landing
   page after signing in) sees the marketing page instead of Explore.
2. Proxy and prompt management live only in Settings, which is reached through
   Profile. In a chat, the settings sheet has pickers whose "manage" links send
   the user out of the chat to Settings.
3. Saving the profile (persona) only redirects during onboarding
   (`/personas?welcome=1`); otherwise the user stays on the page.
4. The character editor's Title (`Ava`) and Short bio fields show sample
   placeholders the owner does not want.
5. Public and Show definition were checked against the API with an owner, a
   second user and a guest: a private character is 404 for others and absent
   from Explore; a hidden definition returns empty personality, scenario and
   examples to others. **One leak:** a non-owner chatting with a public
   character whose definition is hidden can open Prompt preview and read the
   personality, scenario and example dialogue in the system message.

## Definition of Done

- `/` redirects a signed-in user to `/explore` (signed-out users still see the
  landing page). Login keeps going to `/explore`; sign-up keeps going to profile
  setup.
- The chat settings sheet has **Proxy** and **Prompts** tabs with the same
  management as Settings: list, add, edit, test, activate, delete. The
  Generation tab's pickers switch to those tabs instead of leaving the chat,
  and refresh when the user comes back to Generation.
- Saving the profile always redirects to `/explore`.
- No field of the character form has a placeholder (Title, Short bio, Tags, Personality, Scenario, greetings, Example dialogue, image URL, script search).
- Prompt preview for a viewer who is not the creator of a character with a
  hidden definition shows `[Hidden by the creator]` in place of personality,
  scenario and example dialogue. The model still receives the full definition.
- Settings keeps its Proxy, Prompts and Tools tabs, built from the same panels.

## Feature Description

The proxy editor moves out of `app/settings/page.tsx` into
`components/settings/ProxyPanel.tsx`; Settings and the chat sheet both render
it, beside the existing `PromptsPanel`. Its Save and Remove buttons sit at the
end of the panel instead of a bar fixed to the screen, so the panel works
inside the sheet. `ChatService.Preview` redacts the definition for non-owners
before calling `Build`, which stays pure.

## Impacted Files

- [NEW] `docs/plans/settings-in-chat-polish.md`: this plan.
- [NEW] `frontend/components/settings/ProxyPanel.tsx`: proxy list and editor.
  - Reuse check: the editor exists only inline in `app/settings/page.tsx`; a
    second user (the chat sheet) makes it a component, the same as
    `PromptsPanel.tsx`.
- [MODIFY] `frontend/app/settings/page.tsx`: render `ProxyPanel`.
- [MODIFY] `frontend/components/chat/ChatSettingsSheet.tsx`: Proxy and Prompts tabs, controlled tab value, pickers switch tabs.
- [MODIFY] `frontend/app/page.tsx` or `frontend/components/landing/AuthAware.tsx`: redirect a signed-in session to `/explore`.
- [MODIFY] `frontend/app/personas/page.tsx`: save redirects to `/explore`.
- [MODIFY] `frontend/components/character/CharacterEditor.tsx`: no placeholders on Title and Short bio.
- [MODIFY] `backend/src/service/chat/chat_service.go`: `Preview` redacts a hidden definition for non-owners.
- [MODIFY] `backend/test/service/chat/prompt_builder_test.go` or [NEW] `backend/test/service/chat/preview_redaction_test.go`: the redaction.

## Code Shape

### Before / After

`ChatService.Preview` (`chat_service.go`)

```go
// Before
func (service *ChatService) Preview(ctx context.Context, userID int64, chatID string) (BuiltPrompt, error) {
    chat, err := service.owned(ctx, userID, chatID)
    // ...
    input, err := service.promptInput(ctx, chat)
    // ...
    return Build(input), nil
}

// After
func (service *ChatService) Preview(ctx context.Context, userID int64, chatID string) (BuiltPrompt, error) {
    chat, err := service.owned(ctx, userID, chatID)
    // ...
    input, err := service.promptInput(ctx, chat)
    // ...
    if !input.ShowDefinition {
        RedactDefinition(&input)
    }

    return Build(input), nil
}
```

`PromptInput` gains `ShowDefinition bool`, set in `promptInput` to
`character.DefinitionVisible || character.CreatorID == chat.UserID`. It is not
read by `Build`.

### New

```go
const HiddenDefinition = "[Hidden by the creator]"
func RedactDefinition(input *PromptInput) // replaces personality, scenario and example dialogue that are not empty with HiddenDefinition.
```

```ts
interface ProxyPanelProps { onOpenPrompts?: () => void } // proxy list and editor, used by Settings and the chat sheet.
```

### Call flow (after)

```
GET /chats/:id/prompt-preview
└─ ChatService.Preview → promptInput (sets ShowDefinition) → RedactDefinition when hidden → Build
POST /chats/:id/messages
└─ ChatService.Reply → generate → promptInput → Build (full definition, unchanged)
```

### Deleted

Inline proxy state and markup in `app/settings/page.tsx` (moved to
`ProxyPanel`); the fixed Save/Remove bar.

## UI/UX Changes (Lo-Fi)

Chat settings sheet at 390 px, tabs scroll horizontally:

```
Chat settings                         ×
[Generation] [Memory] [Prompt preview] [Proxy] [Prompts] →
```

Generation tab picker row:

```
Proxy   [Command Code · deepseek… ▾]  Manage
Prompt  [CommandCode prompt ▾]        Manage   ← switch tabs, stay in the chat
```

## Flowchart

```mermaid
flowchart TD
    A[Open chat settings] --> B{Tab}
    B -- Generation --> C[Pickers]
    C -- Manage proxy --> D[Proxy tab: ProxyPanel]
    C -- Manage prompt --> E[Prompts tab: PromptsPanel]
    D --> B
    E --> B
    B -- Prompt preview --> F{Viewer owns the character or definition shown?}
    F -- yes --> G[Full system message]
    F -- no --> H[Definition replaced with Hidden by the creator]
```

## Verification Plan

- `TestRedactDefinition_HidesOnlyFilledFields`; Go build, vet, all tests.
- API check (script `visibility.py`): private 404 for others, hidden
  definition empty for others, and Prompt preview redacted for a viewer while
  the reply request still carries the definition (fake LLM request log).
- Playwright at 390 and 1280 px: signed-in `/` lands on `/explore`; chat sheet
  Proxy and Prompts tabs add and activate a proxy and a prompt without leaving
  the chat; profile save lands on `/explore`; editor fields have no
  placeholder.
- `tsc`, `eslint`, `prettier --check`, `next build`.

### Results (1.1)

- `TestRedactDefinition_HidesOnlyFilledFields` and all Go tests pass, live tests included.
- `visibility.py`: private is 404 for a viewer and a guest and missing from Explore; a hidden definition is empty for a viewer and a guest; a viewer's Prompt preview shows `[Hidden by the creator]` while the model request still carries the definition; the owner sees everything.
- Playwright at 390 and 1280 px: login and a signed-in `/` land on `/explore`; Manage switches to the Proxy tab without leaving the chat; a proxy saved there appears in the Generation picker; profile save lands on `/explore`; Title and Short bio have no placeholder; no page errors.
