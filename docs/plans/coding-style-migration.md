# Coding Style Migration

| | |
|---|---|
| **Version** | 1.2 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-21 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-21 | Initial plan: adopt the owner's coding-style skills, vendor them in `.agents/skills`, migrate backend and frontend |
| 1.1 | 2026-12-21 | Definition of Done (TypeScript style): `components/ui/*` keep `cva` for variants and use `twMerge` from `tailwind-merge` to merge a caller's `className`, because without merging an override such as `h-11` loses to the base `h-10`; a plain class string plus a passed `className` uses `twMerge` directly instead of a variant-less `cva`. Added: loading placeholders become named `<Feature>Skeleton` components, the shared page placeholder lives in `components/layout/PageSkeleton.tsx`; the one in-page `<a href>` (script reference) becomes `Link` and its anchor id becomes `reference`; logging moves to `slog` directly (`logger.Setup` sets the default handler) |
| 1.2 | 2026-12-21 | Status set to Done. Verification Plan: all gates, tests and 390/1280 px tours passed; renames done with type-aware tools (Go `go/types`, TypeScript language service) in rounds with collision checks, then two pre-existing shadowed names fixed (`ChatRoom` setter, `AuthForm` session) |

## Problem Statement

The owner keeps a set of coding-style skills (`coding-style-skill`: `go-style`,
`typescript-style`, `naming`, `comments`, `service-repository-infra`,
`code-review`). Kepler was written without them and breaks most rules: tabs
from `gofmt`, prose comments everywhere, one-letter receivers and names such as
`res`, `d`, `p`, several error kinds (`apperr.Invalidf`, `ErrNotFound`, …),
transactions opened inside repositories, `export function` components, `cn()`
instead of `cva`, double quotes and two-space indentation. The owner asked to
migrate everything now and to vendor the skills so every agent uses them.

## Definition of Done

- `.agents/skills/` holds the skill folders; `AGENTS.md` gains §10 pointing to
  them and states precedence: AGENTS.md first, then the skills, then existing code.
- **Errors:** one type `apperr.AppError{Message, StatusCode, Cause}` built
  directly (`&apperr.AppError{Message: "prompt: not found", StatusCode: 404}`).
  Messages are `"<scope>: <what failed>"`, lowercase. `response.FromError`
  maps `StatusCode`; anything else is a logged 500. `ErrNotFound`,
  `ErrForbidden`, `ErrConflict`, `Invalid`, `Invalidf`, `llmprofile.ErrNotConfigured`
  and `uploadsvc.ErrDisabled` are deleted. "No proxy configured" is 412 and the
  chat SSE handler maps 412 to code `llm_not_configured`; uploads disabled is 503.
- **Transactions:** opened by services through `repository.Transactions.Run(ctx,
  func(repositories *repository.Registry) error)`; repository methods are single
  statements. Covers persona and prompt default switching, LLM profile
  activation, character save (greetings + scripts), script save (entries),
  chat start, message add/update (+ chat touch) and memory replace.
- **Go style:** four-space indentation (no `gofmt`), two import groups (stdlib +
  project module, then third party), full-word receivers and variables (no
  `s`, `r`, `p`, `res`, `d`, `i`, `x`, `tmp`, `data`, `info`), `slog.XxxContext`
  with `"<scope>: <what happened>"` messages, snake_case keys, `error` last, no
  Debug. Comments removed except: tooling directives, AGENTS.md §9 `// Owns:` /
  `// Does not own:` headers and state-tier notes (§9.3), and parameter-list
  docblocks. Tests named `TestSubject_Guarantee`, failures as
  `t.Fatalf("expected %v, got %v", want, got)`, fakes hand-written.
- **TypeScript style:** views (`app/**/page.tsx`, `layout.tsx`) are
  `export default function Name()`; every other component is `const Name = (…) =>`
  with `export { Name };` at the end; variants through `cva` (no `cn`/`clsx`;
  `lib/utils.ts` loses `cn`); props as `interface XProps` above components with
  more than three props; full-word names; no comments; four spaces, single
  quotes, semicolons, trailing commas on multi-line literals; `className` never
  hard-wrapped. Prettier is added as a dev dependency with that config.
  `components/ui/*` keep their public APIs (AGENTS.md §1.2), keep `cva` for
  variants and merge a caller's `className` with `twMerge`. Loading placeholders
  are named `<Feature>Skeleton` components.
- Behaviour unchanged: every Go test passes, `tsc`/`eslint`/`next build` clean,
  and the local end-to-end runs (auth, explore search, character editor and
  Tavern import, chat with thinking, swipes and continue, My chats, prompts and
  proxy pickers, scripts) pass at 390 px and desktop.

## Feature Description

A refactor only. Where AGENTS.md and the skills disagree, AGENTS.md wins (its
own precedence rule, repeated in the skills' README): §9 file headers and
state-tier notes stay as the only prose comments; `backend/test/` stays the
test tree; prompt assembly stays in `Build`.

## Impacted Files

Every Go file under `backend/src` and `backend/test`, and every `.ts`/`.tsx`
under `frontend/app`, `frontend/components`, `frontend/lib`, `frontend/http`.
- `[NEW]` `.agents/skills/*` (vendored copy of the owner's skills).
- `[NEW]` `backend/src/repository/transactions.go`: `Transactions.Run`. Reuse check: no transaction runner exists; services cannot touch `*gorm.DB` (AGENTS.md §7.1), so the service-owned transaction needs this repository-side entry.
- `[NEW]` `backend/test/repository/transactions_live_test.go`: runs against `TEST_DATABASE_URL`, skips without it (AGENTS.md §9.5).
- `[NEW]` `frontend/.prettierrc.json`. Reuse check: no formatter config exists.
- `[MODIFY]` `backend/src/service/apperr/errors.go` (single type), `backend/src/http/response/response.go`, all services and handlers that build or map errors.
- `[MODIFY]` `AGENTS.md` (§10).

## Code Shape

```go
// before
var ErrNotFound = errors.New("not found")
func Invalidf(msg string) error { return &Invalid{Message: msg} }
return model.Persona{}, apperr.Invalidf("name must be 1-60 characters")

// after
type AppError struct {
    Message    string
    StatusCode int
    Cause      error
}
func (appError *AppError) Error() string
func (appError *AppError) Unwrap() error
return model.Persona{}, &apperr.AppError{Message: "persona: name must be 1-60 characters", StatusCode: http.StatusBadRequest}
```

```go
// before (repository)
func (r *PersonaRepository) Save(ctx context.Context, persona *model.Persona) error {
    return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { /* clear default; save */ })
}

// after
type Transactions struct { DB *gorm.DB }
func (transactions *Transactions) Run(ctx context.Context, work func(repositories *Registry) error) error
func (repository *PersonaRepository) ClearDefault(ctx context.Context, userID int64, exceptID int64) error
func (repository *PersonaRepository) Save(ctx context.Context, persona *model.Persona) error

// service
err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
    if persona.IsDefault {
        if err := repositories.Persona.ClearDefault(ctx, userID, persona.ID); err != nil {
            return err
        }
    }

    return repositories.Persona.Save(ctx, &persona)
})
```

```tsx
// before
export function ChatCard({ chat, className }: { chat: ChatSummary; className?: string }) {
    return <Link className={`flex … ${className ?? ""}`} …>
}

// after
const ChatCard = ({ chat, className }: ChatCardProps) => {
    return <Link className={chatCardStyle({ className })} …>;
};

export { ChatCard };
```

Call flow: `handler → service (Transactions.Run → repositories in tx) → response.FromError(AppError)`.
Deleted: `apperr.ErrNotFound`, `ErrForbidden`, `ErrConflict`, `Invalid`, `Invalidf`,
`llmprofilesvc.ErrNotConfigured`, `uploadsvc.ErrDisabled`, `lib/utils.cn`,
the repositories' internal `Transaction` blocks.

`UNVERIFIED`: GORM inside `Transactions.Run` with repositories rebuilt on `tx`
behaving like the old in-repository transactions; resolved by
`transactions_live_test.go` and the end-to-end runs.

## UI/UX Changes (Lo-Fi)

None. Pixels should not move; the end-to-end screenshots are compared.

## Flowchart

```
skills vendored → AGENTS.md §10
backend: AppError → transactions → names/comments/imports/slog/tests → 4 spaces → build/vet/test
frontend: prettier config → components const+export → cva → names/comments → tsc/eslint/build
local e2e (390 px + desktop) → push → production check
```

## Verification Plan

- `go build ./... && go vet ./... && go test ./...`; `TEST_DATABASE_URL` set to
  the local Postgres for the live transaction test.
- `grep` gates: no tab-indented line in Go files; no `apperr.Err`/`Invalidf`;
  no `.Transaction(` outside `transactions.go`; no `cn(`/`clsx`; no
  `export function` outside views; no `//` prose in Go outside the allowed forms.
- `npx tsc --noEmit`, `npx eslint`, `next build`; Playwright tours at 390 px and 1280 px.
