---
name: comments
description: Comment rules — no comments by default, code is explained by names and structure, documentation lives in README or the plan doc. Use when writing or reviewing comments, docblocks, NatSpec, or JSDoc.
---

# Comments

**Default: none.**

A comment that describes what the code does, why it exists, how it behaves, or what changed before
is noise. Names and structure carry that meaning. If you can delete the comment without losing
information, delete it.

## Not allowed

- a sentence describing the function, even as a doc comment;
- explaining how it works, step by step;
- explaining why it was built that way, or which alternative was rejected;
- anything about behaviour, performance, cost, or complexity;
- history, bug archaeology, or plan-doc citations;
- numbered narration inside a function body (`// 1. …`, `// 2. …`);
- commented-out code;
- `TODO` markers in committed code.

## The only allowed form

A docblock listing parameter names and what they are — nothing else. No sentence around them, and
no docblock at all when the parameter names already say it.

```go
// ctx: request context.
// email: unique email address.
// name: display name.
func (service *UserService) CreateUser(ctx context.Context, email string, name string) (User, error)
```

If the function needs more than that to be understood, the name or the structure is wrong.

## Not prose, so not affected

Tooling directives and layout markers stay: `// SPDX-License-Identifier`, `/// @custom:oz-upgrades-…`,
linter suppressions, a storage-slot marker recording why a slot is reserved, and a section banner.

## Where documentation goes

The folder's `README.md` or the plan document. One place, not scattered across files.
