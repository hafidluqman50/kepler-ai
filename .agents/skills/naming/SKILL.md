---
name: naming
description: Naming rules for any language — full words, no abbreviations except the ones the language itself uses everywhere, verb-object function names, banned names like data/info/handle/process. Use when naming a variable, function, type, file, or package, or when the user says a name is unclear.
---

# Naming

One rule behind everything here: **a name carries the meaning.** A name is written in full, even
when it is long.

## Variables

- Write the full word: `userID`, `pendingInvoices`, `walletAddress`, `releaseLock`, `externalID`.
- The only abbreviations allowed are the ones the language itself uses everywhere — in Go that is
  `ctx`, `err`, `ok`. Anything a reader would have to decode is written in full.
- Name the value for what it holds, not for its type: `pendingInvoices`, not `dataMap`;
  `emailAddresses`, not `stringArr`.
- Loop variables are descriptive (`pointIndex`, `dayIndex`, `character`), never `i`/`x`.

Banned: `x`, `tmp`, `res`, `d`, `data`, `info`, `obj`.

## Functions and methods

`<Verb><DomainObject>`, tied to the thing they act on:

```
CreateUser         LoadActiveUsers      SaveInvoice
SendWelcomeEmail   parseExpiryDate      toPublicUser
```

Banned: `handle*`, `process*`, `do*`, `*Data`, `*Info`, `*Util`, `*Helper`, and `*Manager` used as
a dumping ground. Framework-mandated names (`handle` on a Laravel job, `__invoke`, `boot`) are the
exception — the framework defines them.

## Types and files

| Thing | Convention | Example |
|---|---|---|
| Go type | noun + role suffix | `UserRepository`, `UserService`, `CreateUserInput` |
| Go file | `snake_case` + role | `user_repository.go`, `payment_service.go` |
| React component | `<Noun><Role>` | `UserListView`, `UserRow`, `TableSkeleton` |
| Hook | `use<Thing>` | `useActiveUsers`, `useSaveInvoice` |
| PHP class | `<Noun><Role>` | `UserService`, `CreateUserAction`, `StoreUserRequest` |
| Module constant | `SCREAMING_SNAKE` | `PAGE_SIZE`, `MAX_RETRIES` |

Booleans read as assertions: `isActive`, `hasPendingInvoices`, `emailVerified`.

## The one short name that is correct

A receiver or `$this`, where the type is printed on the same line as the signature. Everywhere
else, full word.
