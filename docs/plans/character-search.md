# Character Search and Tag Filters

| | |
|---|---|
| **Version** | 1.3 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: server search over name, chat name, bio, tags and creator; multi-tag filter; tag list from real data; pagination; URL state |
| 1.1 | 2026-12-21 | Header: status Done. Verification: local API checks (chat name, tagline, tag text, @creator, AND tags, case-insensitive, guests never see limitless) and a 390 px browser run passed |
| 1.2 | 2026-12-21 | Definition of Done (bug fix): `/public/tags` and `/public/characters` return `[]`, never `null`, when nothing is visible (a guest on production got `null`); Explore also treats a missing list as empty |
| 1.3 | 2026-12-21 | UI: empty-result sentence reads “No characters match “q” tagged A + B.” (was “No characters for tagged …”) |

## Problem Statement

Explore already queries the server, but it is weak enough to feel broken:
only `name` and `tagline` are matched, so a tag or a creator's username finds
nothing; the tag chips are a fixed list (Adventure, Mystery, …) that does not
match the tags characters actually carry; one tag at a time, case-sensitive;
results stop at 24 with no way to see more; the search is not in the URL.

## Definition of Done

- `GET /public/characters?q=&tags=a,b&limit=&offset=`:
  - `q` (trimmed, ≤ 100 chars, `%`/`_` escaped) matches, case-insensitively,
    `name`, `chat_name`, `tagline`, any tag, or the creator's username
    (`@name` searches the creator only).
  - `tags` (comma-separated, up to 10) keeps characters that carry **every**
    tag, case-insensitively. The old `tag=` still works as one tag.
  - Response adds nothing breaking: still a list. `limit` 1–50 (default 24).
  - Each character includes `creator_name`.
- `GET /public/tags?limit=` returns `[{tag, count}]` over the characters the
  viewer may see (public; limited only for signed-out viewers), most used
  first, ties by name; tags are grouped case-insensitively and shown in their
  most common spelling. Default 30, max 100.
- Explore: tag chips come from `/public/tags`; several can be selected
  (toggle); selected chips sit first with ×; "Clear" resets. Typing `#tag` and
  pressing Enter adds a tag. Results load 24 at a time with "Load more".
  `q` and `tags` live in the URL (`/explore?q=ava&tags=Fantasy,Romance`),
  replaced as you type, so a search can be shared and survives reload.
- An empty result says which search and tags matched nothing.

## Feature Description

All matching runs in Postgres. Tags compare through `lower()`; with the data
sizes of a young app this is a sequential scan over public characters, which
is fine; an expression index can follow when it matters.

## Impacted Files

- `[MODIFY]` `backend/src/repository/character_repository.go`: `CharacterFilter.Tags`, wider `ListPublic`, new `PublicTags`.
- `[MODIFY]` `backend/src/service/character/character_service.go`: `ListPublic` validation, `PublicTags`.
- `[MODIFY]` `backend/src/http/handlers/character/handler.go`: parse `tags`, new `Tags` handler.
- `[MODIFY]` `backend/src/http/routes/router.go`: `GET /public/tags`.
- `[MODIFY]` `backend/src/model/character.go`: `CreatorName` (read-only, filled by the list query).
- `[NEW]` `backend/test/service/character/search_test.go`: `ParseTags` and `NormalizeQuery` (pure functions). Reuse check: no character test file exists; the folder mirrors `src/service/character`.
- `[MODIFY]` `frontend/http/client.ts`, `frontend/http/types.ts`, `frontend/app/explore/page.tsx`.
- `[MODIFY]` `README.md` (API table).

## Code Shape

Before:
```go
type CharacterFilter struct { Query string; Tag string; Limit, Offset int; IncludeLimitless bool }
func (r *CharacterRepository) ListPublic(ctx context.Context, f CharacterFilter) ([]model.Character, error)
```
After:
```go
type CharacterFilter struct { Query string; Tags []string; Limit, Offset int; IncludeLimitless bool }
func (r *CharacterRepository) ListPublic(ctx context.Context, f CharacterFilter) ([]model.Character, error)
// joins users for creator_name; q over name/chat_name/tagline/tags/username; every tag must match

type TagCount struct { Tag string `json:"tag"`; Count int `json:"count"` }
func (r *CharacterRepository) PublicTags(ctx context.Context, includeLimitless bool, limit int) ([]TagCount, error)

func ParseTags(raw ...string) []string      // split on commas, trim, dedupe case-insensitively, max 10
func NormalizeQuery(q string) string        // trim, collapse spaces, cap at 100 runes
```
Call flow: `handler.ListPublic → ParseTags/NormalizeQuery → CharacterService.ListPublic → repository`.
Deleted: `CharacterFilter.Tag` (replaced by `Tags`).

## UI/UX Changes (Lo-Fi)

```
Explore                                   [+ Create]
[🔍 Search characters, tags or @creator     ]
[Fantasy ×] [Romance ×]  Clear
Romance 12 · Fantasy 9 · Female 7 · Royalty 3 · …   (scrolls)
[card] [card] [card] …
            [Load more]
```

## Flowchart

```
type / toggle tag → 250 ms debounce → replace URL → GET /public/characters?q&tags&offset=0
Load more → offset += 24 → append
page load → read q, tags from URL; GET /public/tags
```

## Verification Plan

- Go tests for `ParseTags`, `NormalizeQuery`; build and vet.
- Local Postgres with three characters: search by chat name, tag text,
  `@creator`; two tags AND; case-insensitive tag; limitless hidden from
  signed-out viewers in both endpoints.
- Browser 390 px and desktop: chips, multi-select, URL survives reload, Load more.
