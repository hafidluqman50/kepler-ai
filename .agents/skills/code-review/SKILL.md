---
name: code-review
description: Review a diff against the owner's taste — kode belibet, abstraksi berlebihan, komentar bertele-tele, nama tidak jelas, plus per-language style traps. Use when reviewing code, before opening a PR, or when the user asks "cek dulu kodenya". Layer and database-access violations are checked by service-repository-infra.
---

# Review gate

Four things make the owner distrust a change on sight. Each has a replacement.

## 1. Kode belibet

**Smell:** a function you read twice. Nested `if`/`for` inside `if`, a flow jumping across
unrelated files, a name that does not tell you where you are.

```
if (a) {
  if (!b || c) {
    for (row of rows) {
      if (!row.done) {
        if (save(row)) { … }
      }
    }
  }
}
```

**Instead:** guard clauses at the top, one level of nesting maximum, one responsibility per
function.

```
if (!a) return
if (b && !c) return
for (row of rows) {
  if (row.done) continue
  save(row)
}
```

A service that grew to two workflows, or a handler that started doing work, is not a style problem —
follow `service-repository-infra`.

## 2. Abstraksi berlebihan

**Smell:** anything created before its second caller exists.

- `utils`, `helpers`, `common` — a package named after the problem it avoids.
- An interface with one implementation and no test seam.
- `Base*`, `Abstract*`, `*Factory`, `*Manager`.
- A new file for a small amount of state.
- A wrapper whose body is a single forwarding call with nothing added.

**Instead:** write it where it is used. Extract at the third use. If a file is long, split it by
responsibility inside the same service.

## 3. Komentar bertele-tele

**Smell:** a comment that restates code, narrates the flow, or recounts history.

```
// We deliberately do not reuse CreateUser here, because a previous bug caused two
// users to be created and the database silently rebound to the second one.
// See docs/plans/user-refactor.md §4. Changed in commit a3f9bf4.
```

**Instead:** delete it. The story belongs in the folder's `README.md` or the plan doc.

Tooling directives are not prose and stay: `// SPDX-License-Identifier`, `/// @custom:oz-upgrades-…`,
`forge-lint` suppressions, and a storage slot marker that records why a slot is reserved.

## 4. Nama tidak jelas

**Smell:** `data`, `info`, `obj`, `tmp`, `res`, `x`, `handleSomething`, `processData`, `doUpdate`,
or a private abbreviation.

**Instead:** name the value for what it holds, the function for what it does to which object.

---

## Per-language style traps

- **Go:** `gofmt` run over the file (it reintroduces tabs); interface declared next to its
  implementation; tests beside production code when the repo has a test tree; `float64` for money;
  a `Debug` log line.
- **TypeScript:** `export function` or `export const` for a modular component; `export default`
  outside a view; `clsx`/`cn()`; `enum`; `any`; a hard-wrapped `className`.
- **PHP:** inline `dd()`/`dump()`/`var_dump()`/`print_r()`; a missing `strict_types`; untyped
  property or return; Pint not run.
- **Solidity:** `__gap`; custom access-control modifiers; prose NatSpec; `forge fmt` not run.
- **Everywhere:** a hardcoded user-facing sentence when the product generates that text dynamically;
  commented-out code; a plan/spec document the repo's rules say must be updated.

## Layer traps

Logic in a controller, a query outside a repository, a transaction in the wrong layer, a helper
inside a service folder, or `errors.New`/`throw new \Exception` scattered per package — those are
`service-repository-infra` violations, and they block the review.

In a contract system: accounting recalculated in three places, a `VaultUtils.sol` beside the vault,
an adapter added with no external protocol to isolate, separate storage or a proxy added without the
requirement — those are `solidity-infra` violations, and they block the review.

## Before reporting done

- [ ] Every new function passes the "and" test.
- [ ] Split pieces are private methods in the same service, behind one entry point.
- [ ] No new helper before its third caller.
- [ ] Added comments are parameter descriptions only.
- [ ] Errors go through the single error type.
- [ ] The change was actually exercised, not just compiled.
