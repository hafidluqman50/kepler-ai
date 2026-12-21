# Scripts (Lorebook and Advanced)

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Implemented |
| **Date Created** | 2026-12-20 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-20 | Reusable scripts replace per-character lorebooks; advanced JavaScript in a sandbox |
| 1.1 | 2026-12-21 | Lorebook matching, recursion, placement and budget move to `lore-adherence.md` |

## Problem Statement

A lorebook lived inside one character, so a shared world had to be copied
into every character, and nothing could react to the chat beyond keyword
matches. Janitor AI solves both with standalone scripts: lorebooks and
JavaScript that any character can use.

## Definition of Done

- Migration 004: `scripts`, `script_entries`, `character_scripts`; every
  existing lorebook becomes a private lorebook script of the character's
  creator, attached to it; `lorebook_entries` dropped.
- Script fields: name (100), kind, theme (11 swatches), description (500),
  image URL, message depth 1–10, public flag; entries with keys, always
  active, enabled, priority; or code (20 KB).
- `/api/v1/scripts` CRUD, `/public/scripts` list and detail, `/scripts/run`
  dry run. Characters take `script_ids` (max 20, in order); only own,
  public, or already attached scripts may be used. Others see a private
  script's name, never its content.
- Prompt: each lorebook uses its own depth; entries sorted by priority;
  advanced scripts run in order before the prompt is built; the preview
  reports active entries, errors, logs and time per script.
- Sandbox (`src/scripting`): fresh goja runtime, no host objects, 150 ms
  budget, 200-frame stack, capped `repeat`/`padStart`/`padEnd`/`join`/
  `fill`/`Array.from`, no typed arrays, heap watchdog (64 MB growth), four
  concurrent runs, capped outputs. Failures never change the prompt.

## Notes

- Built with Go 1.27; goja tracks its latest commit (2026-12-18).
- The sandbox runs in the API process. For a large public deployment, move
  script runs to a separate worker process with an OS memory limit.
