# coding-style-skill

My personal coding style, split into small [Agent Skills](https://agentskills.io) — one folder per
topic, each with its own `SKILL.md`. Agents discover them by the folder name and the frontmatter
`description`.

Three kinds of skill, deliberately separated:

- **backend architecture** — `service-repository-infra`: handler → service → repository, and the
  rules that keep every database call behind a repository.
- **contract structure** — `solidity-infra`: entry surface → flow → storage → adapters. Contracts
  have no service and no repository, so this is its own skill.
- **language style** — `go-style`, `php-style`, `typescript-style`, `solidity-style`: syntax,
  formatting, naming of constructs. Nothing about layering, so the same file works in any project
  that uses that language.

`code-review` is the gate for all of them.

## Skills

| Folder | Covers |
|---|---|
| `service-repository-infra/` | handler → service → repository; one service per workflow, callable from handlers and other services; no helpers/utils in a service folder; every database call behind a repository; transactions owned by the service; one global error type; wrapper + private steps; guard clauses; extract at the third use |
| `solidity-infra/` | entry surface → flow → storage → adapters; one flow function per business verb; a single storage layer owning every slot; adapters per external protocol; the contract split derived from the business flow |
| `naming/` | full words before abbreviations, verb-object function names, banned names |
| `comments/` | no comments by default; docs live in README or the plan doc |
| `go-style/` | Go syntax only — imports, ctx first, receivers, struct layout, slog format, loops, tests, indentation |
| `typescript-style/` | React/Next syntax only — view vs modular component, cva, prop shapes, language rules |
| `php-style/` | PHP/Laravel syntax only — strict types, PSR-12/Pint, tests, no debug dumps |
| `solidity-style/` | custom errors with values, layout order, append-only storage, NatSpec, Foundry tests |
| `code-review/` | the four rejections and the per-language style traps |

Database access, data fetching, wallet writes, transactions, and error construction live in
`service-repository-infra` — not in the language skills. Contract structure lives in
`solidity-infra`.

## Install

**Command Code** discovers skills recursively, so cloning the repository inside the skills
directory registers every folder:

```sh
git clone <repo-url> ~/.agents/skills/coding-style-skill
```

Verify after cloning: the folder must appear in the skill list the agent sees. If discovery turns
out to be one level only, fall back to the per-folder links below.

**Claude Code** looks one level deep at `~/.claude/skills/<name>/SKILL.md`, so each folder has to
be linked or copied in:

```sh
git clone <repo-url> ~/coding-style-skill

# link — edits here apply immediately
for dir in ~/coding-style-skill/*/; do
  ln -sfn "$dir" ~/.claude/skills/"$(basename "$dir")"
done

# or copy — must re-copy after edits
cp -R ~/coding-style-skill/*/ ~/.claude/skills/
```

For a single project, use the same paths relative to the repo: `.agents/skills/…` or
`.claude/skills/…`.

## Precedence

1. A repository's own rules (`AGENTS.md`, `CLAUDE.md`) win over these skills.
2. These skills win over existing code in a repo. Existing code is not evidence of taste — a lot
   of it was AI-generated.
3. They apply to new code. Touch a file for the change, write your lines this way, and leave the
   surrounding legacy alone. No style migrations unless asked.

## Editing

- Each folder name must equal its frontmatter `name` (lowercase letters, digits, hyphens).
- Frontmatter stays on `name` and `description` — the two fields every implementation reads.
  Tool-specific fields break portability.
- The description is the only thing an agent sees before loading a skill, so it must state what
  the skill covers and the words a user would actually say.
- Keep each `SKILL.md` short; detail that only some changes need does not belong in it.
- Architecture rules go in the architecture skill for their domain — `service-repository-infra` for
  backend, `solidity-infra` for contracts — never in a language skill. If a language skill needs to
  mention one, link to it instead of restating it.

## Known gaps

- `php-style/` maps the principles onto Laravel conventions but was not observed from a real PHP
  codebase yet — treat its small details as unconfirmed.
- `service-repository-infra` documents Go, PHP/Laravel, and TypeScript. Rust and Python would need
  their own mapping before the skill is trusted there.
- Solidity has **no per-standard template on purpose**: ERC-4626, ERC-3646-class, and ERC-20 each
  expose a different entry surface, so `solidity-infra` states the jobs and a method to derive them
  from the flow. The number of contracts is an output of that method, never a starting point.
- Four spaces in Go is a deliberate deviation from `gofmt`; it will fight any tool that reformats
  the file.
