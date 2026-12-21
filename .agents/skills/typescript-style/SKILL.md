---
name: typescript-style
description: TypeScript and React/Next.js syntax and formatting only — default-function views, const components exported at the end, cva variants, prop shapes, language rules, indentation. Use when writing or reviewing frontend code. Data access, query hooks, wallet writes, and errors live in service-repository-infra.
---

# TypeScript / React / Next.js — style

This skill is style only. Where data comes from, how a hook reaches the server, how state is
replaced, and how an error is built is `service-repository-infra`.

## Two component shapes, chosen by role

```tsx
// A view — page-level, the thing a route renders.
export default function Users(): React.ReactNode {
    return <Layout>{/* … */}</Layout>;
}
```

```tsx
// A modular component — imported by views and other components.
interface UserRowProps {
    user: User;
}

const UserRow = ({ user }: UserRowProps) => {
    return <div className={rowStyle({ active: user.active })}>{user.email}</div>;
};

export { UserRow };
```

- Modular components: declare `const`, export at the **end** with `export { X };`. Never
  `export const` at the declaration, never `export default`.
- Views are the only `export default`, and only as `export default function Name()`.
- Props: `interface XProps` above the component for more than ~3 props; inline `{ a: T; b?: U }`
  for small local pieces.
- A sub-component lives below the exported component in the same file until it is reused, then it
  gets its own file.

## Styling

**Variants use `cva`.** Not `clsx`, not `cn()`, not template-literal composition.

```tsx
const rowStyle = cva('flex items-center gap-[12px] border-t px-[16px]', {
    variants: {
        active: { true: 'bg-[var(--surface)]', false: '' },
        tone: { neutral: 'text-[var(--text)]', muted: 'text-[var(--text-muted)]' },
    },
    defaultVariants: { active: false, tone: 'neutral' },
});
```

Add `class-variance-authority` when variants are first needed; do not hand-roll a substitute to
avoid the dependency. Colours come from the project's CSS variables, never raw hex beyond a
one-off design value.

## Language rules

- `strict` stays on. No `enum` — string-literal unions (`'draft' | 'published'`). No `any`;
  `unknown` plus narrowing is the escape hatch.
- Local state is `useState` + `useMemo`; no extra state library beyond what the project already
  has.
- Event props are `onX`; local handlers are imperative verbs (`save`, `publish`).

## Loading display

Loading states are `<Feature>Skeleton` components. Do not render a skeleton for state that provably
has no data.

## Indentation

Four spaces, single quotes, semicolons. A trailing comma on every multi-line literal and argument
list, none on a single-line one. A long `className` stays on one line — never hard-wrap it.

Consecutive blocks get one blank line between them — two `if` statements, a guard ladder, a block
followed by one more statement, and the final `return`. Never stack them directly against each other.
