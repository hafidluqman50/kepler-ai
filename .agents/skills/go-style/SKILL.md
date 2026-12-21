---
name: go-style
description: Go syntax and formatting only — import grouping, ctx-first signatures, receiver and field naming, struct layout, slog field format, background loops, stdlib tests, indentation. Use when writing or reviewing Go code. Layering, repository access, transactions, and errors live in service-repository-infra.
---

# Go — style

This skill is style only. Where a handler, service, and repository sit, what may touch the database,
and how errors are built is `service-repository-infra` — those rules are the same in any Go project
with a domain-driven layout, so they are not repeated here.

## Imports

Two groups. Group 1 = stdlib **and** the project's own module, sorted together. Group 2 =
third-party. Alias project packages when the directory name and package name differ.

```go
import (
    "context"
    "log/slog"
    "example.com/project/internal/model"

    "github.com/google/uuid"
)
```

## Signatures

- `ctx context.Context` is always the first parameter. Unused → `_`.
- Names are written in full, except the abbreviations Go itself uses everywhere: `ctx`, `err`, `ok`.
- Receivers are never a single letter or an abbreviation: `service`, `repository`, `handler`.
- Constructors are `NewXxx` returning `*T`.

## Structs

Exported fields first, semantic groups separated by a blank line, unexported state last.

```go
type UserService struct {
    Users      *repository.UserRepository
    Notifier   Notifier

    pendingCache map[int64]User
    interval     time.Duration
}
```

Persistence tags and table mapping are model concerns, not style — see `service-repository-infra`.

## Logging

```go
slog.ErrorContext(ctx, "user: save failed", "user_id", userID, "error", err)
slog.InfoContext(ctx, "user: registered", "user_id", user.ID, "duration_ms", elapsed)
```

- `slog.XxxContext` whenever a ctx exists.
- Message: `"<scope>: <what happened>"`, lowercase, no trailing period.
- Keys snake_case; `error` always last. Timing is `time.Since(x).Milliseconds()`.
- `Debug` is never used.

## Concurrency

- Background loops are a `Start(ctx)`/`Stop()` pair: ticker, `select` over `stopCh`, `ctx.Done()`,
  `ticker.C`, and `ticker.Stop()` on every exit path.
- `sync.Mutex` with `defer Unlock()` on the next line.
- Work that must outlive the request uses `context.WithoutCancel` plus its own timeout.
- No `errgroup` unless the project already uses it.

## Tests

- If the repo keeps a dedicated test tree, tests live there — never beside production code.
- stdlib `testing`; no testify. `if got != want { t.Fatalf("expected %v, got %v", want, got) }`.
- Names state the guarantee: `TestUserService_RejectsDuplicateEmail`.
- Fakes are hand-written in the test file, never generated.
- Integration tests skip on a missing `TEST_DATABASE_URL`, fail on a missing `DATABASE_URL`, and
  clean up with `t.Cleanup`. Files that may call a real external service end in `_live_test.go`.

## Indentation

Four spaces, never tabs. `gofmt` is not part of the loop — run it only when explicitly asked,
because it rewrites indentation to tabs. Never hand-align assignments, struct tags, or comments.

Consecutive blocks get one blank line between them — two `if` statements, a guard ladder, a block
followed by one more statement, and the final `return`. Never stack them directly against each other.
