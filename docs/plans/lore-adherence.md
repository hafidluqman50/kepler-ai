# Lore Adherence

| | |
|---|---|
| **Version** | 1.4 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: whole-word keys, recursive activation, per-script placement (world info or in chat at a depth), lore token budget, canon line in the default prompt, activation reasons in Prompt preview |
| 1.1 | 2026-12-21 | Review fixes. Problem Statement 3: clearer wording. Definition of Done: dropped the confusing slash-key sentence (keys stay plain text); the canon line lives with the lore for every prompt, not in `DefaultGlobalPrompt`; in-chat lore carries the canon line too. Feature Description and Code Shape updated to match |
| 1.2 | 2026-12-21 | Approved. Definition of Done and UI/UX: guidance copy in the script editor and the character editor on what goes in lore (world knowledge shown when mentioned; core rules as short always-active entries), the character definition (what matters every reply) and the prompt (writing rules). Impacted Files: `CharacterEditor.tsx` |
| 1.3 | 2026-12-21 | Implemented. Impacted Files: the Tavern import in `CharacterEditor.tsx` sets world / 2 on the lorebook it creates. Feature Description: keys in Chinese, Japanese, Korean or Thai script match as substrings because those scripts have no spaces between words; the budget stops at the first entry that does not fit, so every lower-priority entry is left out too. Verification Plan: results recorded |
| 1.4 | 2026-12-21 | Status: Done. Results: migration 009 applied on Neon main after owner approval, then deployed |

## Problem Statement

The owner wants the model to really follow a character's lore, not treat the
character as an empty shell. Today (`prompt_builder.go`, `activeLore`):

1. **Keys match as substrings.** A key `an` or `ice` fires inside unrelated
   words (`Diana`, `nice`), which floods the prompt with lore that has nothing
   to do with the scene and dilutes the entries that matter.
2. **No recursion.** An active entry that mentions another entry's key (the
   kingdom entry names its capital) does not pull that entry in, so the model
   sees half the picture.
3. **Lore always sits in the system message**, above the whole history. In long chats it is thousands of tokens away from the
   turn being written, and models follow recent text far more than distant
   text. There is no way to put a lorebook close to the latest messages.
4. **No lore budget.** A large lorebook can take the whole context; history is
   then cut to one message and nothing reports which lore was cut.
5. **Nothing tells the model the world info is canon.** The default prompt
   covers role and format only.
6. **Prompt preview lists active titles only**, not why each fired or where it
   was placed, so a creator cannot debug a lorebook.

## Definition of Done

- A key matches only as a whole word or phrase, case-insensitive, in any
  script (Unicode letters and digits count as word characters). Keys stay
  plain text; no regular expressions.
- Active entries are scanned for other entries' keys, up to 2 extra rounds.
  An entry activates once. Recursion reads entry content only, never history
  again.
- Each lorebook script has a **placement**: `world` (the World info section of
  the system message, today's behaviour and the default) or `chat` (a system
  message inserted `insert_depth` messages before the end of history, 0–10,
  default 2). Advanced scripts' world info follows the same setting.
- Lore gets at most **25 %** of the prompt budget (context minus reply
  tokens). When active lore exceeds it, the lowest-priority entries are left
  out whole (never cut mid-entry); always-active entries are kept before
  key-matched ones at equal priority. Lore is placed before history is
  trimmed, so history shrinks first, as today.
- One canon line (format and role only): world info is canon for this story;
  use it when relevant and never contradict it. It is written by `Build` at the
  end of every lore block, `world` and `chat`, so it works with the default
  prompt and with every custom prompt. `DefaultGlobalPrompt` is not changed.
  No lore active → no canon line.
- Prompt preview lists each active entry with its reason (`always`, `key:
  <key>`, `via: <entry>`), its placement, and any entry left out by the
  budget.
- The script editor explains, with a power-system example, what belongs in lore
  (world knowledge that appears when mentioned; core rules as short
  always-active entries), and the character editor's Definition tab says what
  belongs in the definition versus a lorebook and the prompt.
- Migration 009 adds the two script columns. Nothing in `Build` does I/O.

## Feature Description

Lore activation stays inside `Build` (AGENTS.md §4). It becomes three steps:

1. **Match** — each enabled entry: always-active, or a whole-word key found in
   the script's last `message_depth` messages.
2. **Recurse** — up to 2 rounds: entries not yet active are matched against the
   content of the entries that activated in the previous round.
3. **Fit** — sort by priority (desc), always-active first, then by script
   order; keep entries while the running total stays within the lore budget.

Kept entries are grouped by placement. `world` entries form the World info
section as today, followed by the canon line. `chat` entries are grouped per
depth into one system message headed `[World info]`, ending with the canon
line, and inserted into the kept
history at that depth, using the same insertion rule as the author's note
(when both land at the same index the lore message comes first).

## Impacted Files

- [NEW] `docs/plans/lore-adherence.md`: this plan.
- [MODIFY] `docs/plans/scripts.md`: 1.1, points here for placement and matching.
- [NEW] `backend/migrations/009_lore_placement.sql`: `scripts.lore_placement`, `scripts.insert_depth`.
  - Reuse check: `message_depth` is the scan window, a different thing; the
    columns belong on `scripts` because placement is a per-lorebook choice and
    `script_entries` would make every entry carry it.
- [MODIFY] `backend/src/model/script.go`: `LorePlacement`, `InsertDepth`, constants `LoreWorld`, `LoreChat`.
- [MODIFY] `backend/src/service/script/script_service.go`: save and validate the two fields.
- [MODIFY] `backend/src/service/chat/prompt_builder.go`: matching, recursion, budget, placement, canon line, `LoreReport`.
- [NEW] `backend/src/service/chat/lore_activation.go`: the three steps above, pure.
  - Reuse check: `activeLore` lives in `prompt_builder.go`; it grows from one
    loop to match/recurse/fit plus a word matcher, so it moves to its own file
    owned by the chat package (`// Owns:` header). `Build` still calls it and
    stays the only place deciding order.
- [MODIFY] `backend/src/service/chat/chat_service.go`: `applyScripts` copies placement and depth onto each `LoreEntry`.
- [MODIFY] `backend/test/service/chat/prompt_builder_test.go` and [NEW] `backend/test/service/chat/lore_activation_test.go`.
- [MODIFY] `frontend/http/types.ts`: `Script.lore_placement`, `Script.insert_depth`, `PromptPreview.lore`.
- [MODIFY] `frontend/components/script/ScriptEditor.tsx`: placement and depth controls (lorebook and advanced).
- [MODIFY] `frontend/components/chat/ChatSettingsSheet.tsx`: lore list in Prompt preview.
- [MODIFY] `frontend/components/character/CharacterEditor.tsx`: guidance line on the Definition tab.
- [MODIFY] `README.md`, `AGENTS.md` §4 (lore activation now includes recursion, placement, budget).

## Code Shape

### Before / After

`LoreEntry`

```go
// Before
type LoreEntry struct {
    Title string
    Keys []string
    Content string
    AlwaysActive bool
    Priority int
    Depth int
    Script int
}

// After
type LoreEntry struct {
    Title string
    Keys []string
    Content string
    AlwaysActive bool
    Priority int
    Depth int          // scan window (message_depth)
    Script int
    Placement string   // model.LoreWorld or model.LoreChat
    InsertDepth int    // messages from the end, for LoreChat
}
```

`Build` (lore part)

```go
// Before
lore := activeLore(input.Lore, input.History, input.LoreScanMessages)
// ... every entry joined into loreText → "World info" section

// After
activation := ActivateLore(input.Lore, input.History, input.LoreScanMessages, loreBudget(input))
worldText := joinLore(activation.Placed(model.LoreWorld))
if worldText != "" {
    worldText += "\n\n" + LoreCanon
}
// ... "World info" section uses worldText
// ... after history is trimmed: insertAtDepth(messages, chatLoreMessages(activation), ...)
```

`BuiltPrompt` gains `Lore []LoreReport` (`ActiveLore []string` stays for
compatibility, filled from the kept entries).

### New

```go
const LoreCanon = "Treat this world info as canon for this story: use it when it is relevant and never contradict it."
const LoreBudgetShare = 0.25
const loreRecursionRounds = 2

type LoreReport struct {               // one row in Prompt preview
    Title string `json:"title"`
    Reason string `json:"reason"`      // "always", "key: <key>", "via: <title>"
    Placement string `json:"placement"`
    InsertDepth int `json:"insert_depth,omitempty"`
    Tokens int `json:"tokens"`
    Dropped bool `json:"dropped,omitempty"`
}

type LoreActivation struct {           // per-request result of ActivateLore
    Kept []activeEntry
    Reports []LoreReport
}

func ActivateLore(entries []LoreEntry, history []HistoryMessage, scanN, budget int) LoreActivation // match, recurse, fit.
func matchKey(text, key string) bool                       // whole-word, case-insensitive, Unicode-aware.
func loreBudget(input PromptInput) int                     // LoreBudgetShare of (ContextTokens - MaxReplyTokens); unlimited when ContextTokens <= 0.
```

### Call flow (after)

```
ChatService.Reply / Preview
└─ promptInput → applyScripts (LoreEntry gets Placement, InsertDepth)
   └─ Build
      ├─ ActivateLore → match → recurse (≤2) → fit to budget
      ├─ system: … World info (world entries + LoreCanon) …
      ├─ trim history to the remaining budget
      └─ insert author's note and in-chat lore messages at their depths
```

### Deleted

`activeLore` (replaced by `ActivateLore`).

### UNVERIFIED

1. That models follow in-chat lore better than system lore is the owner's goal
   and common SillyTavern practice, not something tests can prove. Resolved by a
   live chat check with the owner's DeepSeek profile (Verification Plan).

## UI/UX Changes (Lo-Fi)

Script editor (lorebook), under Message depth, 390 px:

```
Where the lore goes
( World info )  ( In the chat )
In the chat: 2 messages from the end   [ − ]  2  [ + ]
Close to the latest messages, so the model keeps it in mind in long chats.
```

Guidance in the script editor (lorebook):

```
Lore is world knowledge the model reads when the story mentions it.
Put the core rules (how the power system works) in a few short always-active
entries, and details (each technique, clan, place) behind keys.
Writing rules belong in your prompt.
```

Prompt preview:

```
Lore
• Kingdom of Asra    key: asra        world    120 tok
• Capital Veyl       via: Kingdom…    world     80 tok
• Mira's scar        always           chat · 2  40 tok
• Old war            key: war         left out (lore budget)
```

## Flowchart

```mermaid
flowchart TD
    A[Enabled entries] --> B{Always active?}
    B -- yes --> K[Active]
    B -- no --> C{Whole-word key in last N messages?}
    C -- yes --> K
    C -- no --> D[Waiting]
    K --> E{Round < 2 and new entries?}
    E -- yes --> F[Scan new entries' content for waiting keys] --> K
    E -- no --> G[Sort: priority, always first, script order]
    G --> H{Fits lore budget?}
    H -- yes --> I{Placement}
    H -- no --> J[Left out, reported]
    I -- world --> L[World info + canon line]
    I -- chat --> M[System message at insert depth]
```

## Verification Plan

- `lore_activation_test.go`: whole-word (`ice` not in `nice`, Indonesian and
  Japanese text), recursion two rounds and no further, an entry activates once,
  budget drops lowest priority whole, always-active kept first, reasons.
- `prompt_builder_test.go`: world entries plus canon line in the system
  message; chat entries at depth 0, 2 and beyond history; same index as the
  author's note; no lore → no canon line; history trimmed before lore.
- Go build, vet, all tests including live; migration 009 on the local DB and
  the Neon test branch, then on main **after the owner approves**.
- Playwright 390 / 1280: script editor saves placement and depth; Prompt
  preview shows reasons and left-out entries.
- Live: a chat with a lorebook set to In the chat, depth 2, after 30+
  messages; the reply uses a lore fact that only the lorebook holds.

### Results (1.3)

- `lore_activation_test.go` (8 tests) and every other Go test pass, live tests included.
- Local API: with a lorebook set to In the chat, depth 2, the model request
  has `[World info]` two messages from the end with the canon line; `nice`
  did not fire the `ice` key; `Amaterasu` pulled `Mangekyo` (`via:`); an
  invalid placement is refused with `script: lore placement must be world or chat`.
- Playwright 390 / 1280: the script editor loads and saves placement and depth;
  Prompt preview lists reasons, placement and tokens; no page errors.
- Migration 009 applied locally, on the Neon test branch, and on Neon main after owner approval.
