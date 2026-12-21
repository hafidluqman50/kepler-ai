---
name: service-repository-infra
description: Layering for business code — handler → service → repository, one service per workflow, no helpers or utils inside a service folder, every database call behind a repository, transactions owned by the service, one global error type at the boundary, plus the function decomposition and guard-clause rules those layers follow. Use when writing or reviewing a service, repository, handler, use case, transaction, or any code that reads or writes the database.
---

# Service, repository, infrastructure

One line decides everything in this skill:

```
handler / controller  →  service  →  repository  →  database
```

- **Handler** parses input, validates through the framework's validator, calls **one** service, and
  shapes the response. No business rule, no query, no transaction.
- **Service** is one business workflow — the business logic itself. It is callable from a handler
  *and* from another service.
- **Repository** is the only code that talks to the database. Any persistence call — ORM, query
  builder, raw SQL, cached read, queue write — sits behind it.
- **Infra clients** (mail, storage, chain, third-party HTTP) follow the same rule: one module per
  external system, called from a service, never from a handler.

If a process needs data: service → repository. Not handler → repository, not a model static call
from a view, not a query inside a job, a component, or a command.

## Placement

| Layer | Holds | Never holds |
|---|---|---|
| handler / controller | input parsing, validation, one service call, response mapping | queries, business rules, transactions, loops over records |
| service | workflow order, guard clauses, transaction scope, repository and infra calls | SQL, ORM calls, HTTP request/response types |
| repository | queries, ORM models, persistence mapping | business rules, response shape, HTTP status |
| infra client | one external system | business rules, other repositories |

## Service shape

- **One service, one workflow.** The exported name is a verb-object: `RegisterUser`,
  `SendInvoice`, `SyncOrders`.
- **A service is reusable.** A handler may call it, another service may call it. It takes plain
  inputs, returns domain values, and knows nothing about the transport that called it.
- **No helpers inside a service folder.** No `helpers/`, `utils/`, `common/`, `shared/`, no
  `user_helper.go`, no free function beside the class. A step is a private method of the same
  service, and the public method is the only entry point.
- **Files split by stage, not by type.** `user_service.go` (entry point), `user_validation.go`,
  `user_storage.go`, `user_notification.go`. Where a class cannot span files (PHP, Java), a stage
  becomes its own single-purpose class instead of a private method.
- **Visibility follows reuse.** Private by default; public when a second consumer genuinely needs
  it — not for symmetry, not so a test can reach it.

## Function shape inside a service

The test: **can you describe it with the word "and"?** Then it is two functions and a wrapper.

```
RegisterUser()              the only entry point
  ├─ validateNewUser()         one context
  ├─ saveUser()                one context
  └─ sendWelcome()             one context
```

- Guard clauses at the top, one level of nesting maximum.
- The wrapper only sequences steps and forwards errors; every step takes its inputs explicitly
  and returns.
- Duplicate two or three lines rather than extract. **Extract at the third use.**
- No `Base*`, `Abstract*`, `*Factory`, `*Manager`; no interface with one implementation and no test
  seam. If a reader opens three files to follow one request, the layering is wrong.

```go
func (service *UserService) RegisterUser(ctx context.Context, email string, name string) (User, error) {
    input, err := service.validateNewUser(ctx, email, name)
    if err != nil {
        return User{}, err
    }

    user, err := service.saveUser(ctx, input)
    if err != nil {
        return User{}, err
    }

    return user, service.sendWelcome(ctx, user)
}
```

## Transactions

- Opened by the service that owns the workflow — never the repository, never the handler.
- One transaction per workflow. A step that must not fail the request (welcome email, event emit)
  runs after the commit and logs on failure.
- Every write that must land together is inside the same service call.

## Errors

**One global error type, constructed directly.**

```php
throw new AppException('user: email already taken', 409);
```

```go
return User{}, &AppError{Message: "user: email already taken", StatusCode: http.StatusConflict}
```

- No named constructor per failure, no error-kind enum, no subclass per case. A handler maps a
  status code; it does not need the name of the failure.
- Message: `"<scope>: <what failed>"`, lowercase, no trailing period. Status: the HTTP code the
  boundary returns. Cause: wrapped, so unwrapping still works.
- The service returns the error. No logging on the main path.
- Only the outermost boundary (HTTP handler, console command) logs what becomes a response.
- Client-facing messages never leak the cause.

```go
var appError *AppError
if errors.As(err, &appError) {
    response.Error(c, appError.StatusCode, appError.Message)
    return
}
response.InternalError(c, "unexpected error")
```

## Per language

### Go
- Repository lives under `internal/repository`; the service holds it as an exported field and calls
  methods, never `db.*`.
- Lookups return `(T, bool, error)` and swallow `gorm.ErrRecordNotFound`. Domain values come back
  by value; pointers only for constructors, long-lived services, and nullable columns.
- GORM models carry both tags with an explicit column, plus `TableName()`:

```go
DeletedAt *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`

func (User) TableName() string { return "users" }
```

- Money is `string` or `math/big`, never `float64`.
- Constructors are `NewXxx` returning `*T`; wiring happens in one registry, not a container.
- Background work that writes goes through the same service: the loop calls `service.SyncOrders`,
  it does not query.

### PHP / Laravel
- Controller: authorize → FormRequest → **one** service call → Resource.
- The service holds the repository; Eloquent stays inside the repository.
  `DB::transaction(fn () => …)` lives in the service.
- `AppException extends RuntimeException` with `(string $message, int $status, ?Throwable $previous)`.
- Validation in a FormRequest, never inline; mass assignment explicit; money `int` minor units or a
  decimal string.

### TypeScript
- A component never calls `fetch`. Hook → one named api-client function per endpoint (the
  repository role) → server; the api client builds `ApiError` with message and status.
- The newest response **replaces** state — no append/merge helper, no synthetic ids, no optimistic
  rows. Poll only as a fallback to a live channel, never alongside it.
- On-chain writes: validate inputs → ensure chain → check allowance and approve → simulate → send
  with an explicit `chainId` → wait for receipt → parse event → record it → invalidate the affected
  queries.

