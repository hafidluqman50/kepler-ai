---
name: php-style
description: PHP and Laravel syntax and formatting only — strict types, typed properties and returns, PSR-12 and Pint, brace placement, test framework usage, no debug dumps, indentation. Use when writing or reviewing PHP or Laravel code. Controllers, services, repositories, transactions, and errors live in service-repository-infra.
---

# PHP / Laravel — style

This skill is style only. What a controller may do, where the service and repository sit, where a
transaction opens, and how an exception is built is `service-repository-infra`.

## Types and declaration

- `declare(strict_types=1);` at the top of every file.
- Typed properties, typed parameters, typed return types everywhere — including `void` and `never`.
- Constructor promotion for injected dependencies; `readonly` when it is never reassigned.

## Formatting

- PSR-12 via Pint; the project's `pint.json` wins, otherwise Pint defaults.
- Braces on their own line for classes and methods, on the same line for control structures.
- Four spaces, no trailing whitespace, one blank line between methods.
- Run Pint before every commit.

## Tests

- Pest or PHPUnit, whichever the project already uses.
- Names state the guarantee: `it('rejects a duplicate email')`.
- `RefreshDatabase` for anything touching the DB.

## Never in committed code

`dd()`, `dump()`, `var_dump()`, `print_r()`, commented-out code, a `TODO` marker.

## Indentation

Four spaces, PSR-12. Braces on their own line for classes and methods, on the same line for
control structures. Pint is the formatter.

Consecutive blocks get one blank line between them — two `if` statements, a guard ladder, a block
followed by one more statement, and the final `return`. Never stack them directly against each other.
