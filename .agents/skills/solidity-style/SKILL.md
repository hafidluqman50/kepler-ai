---
name: solidity-style
description: Solidity and Foundry syntax and formatting only — custom errors with values, contract layout order, append-only storage, underscore internals, parameter-only NatSpec, test naming. Use when writing or reviewing Solidity contracts or Foundry tests. How many contracts and which supporting pieces live in solidity-infra.
---

# Solidity / Foundry — style

This skill is style only. How many contracts a system needs — core, factory, adapter, separate
storage, proxy — and what triggers each addition is `solidity-infra`.

## Errors

One custom error per case, carrying the offending values. No `require` with a message string in
production contracts (mocks and hard numeric caps excepted).

```solidity
error InsufficientBalance(uint256 available, uint256 required);
error OrderNotFound(uint256 orderId);

if (available < required) {
    revert InsufficientBalance(available, required);
}
```

Errors are declared at file scope, above the contract. No custom modifiers for access control —
`onlyRole(...)` and `whenNotPaused` sit inline on the signature.

## Layout order

1. `// SPDX-License-Identifier` → `pragma` → brace imports (external dependencies → local).
2. File-scope errors.
3. `contract X is A, B, C {`
4. `using ... for ...;`
5. Constants.
6. Enums and structs.
7. Immutables and state variables.
8. Mappings, with named keys: `mapping(uint256 orderId => Order) public orders;`
9. Events.
10. `constructor` (with `/// @custom:oz-upgrades-unsafe-allow constructor`).
11. `initialize(...) external initializer`.
12. Feature sections in lifecycle order, separated by `// ─── Name ───` banners.
13. Internal functions.
14. `_authorizeUpgrade` last.

## Upgrades

- Append-only storage. Never reorder, retype, or remove a slot.
- No `__gap` arrays. A removed variable keeps its slot with a `// preserve slot` note.
- `initializer` on `initialize`, `_disableInitializers()` in the constructor, `_authorizeUpgrade`
  role-gated.
- When bytecode hits the size limit, split the logic into a delegatecall target that shares the
  same storage base — thin `external` stubs forwarding calldata.

## Naming

- Internal functions `_`-prefixed: `_requireOpen`, `_sortTokens`, `_transferOut`.
- Constructor and setter params take a trailing underscore: `address owner_`, `address token_`.
- Constants SCREAMING_SNAKE; numeric literals use `_` separators: `10_000`, `2_500_000`.
- Booleans read naturally: `executed`, `processed`, `isInitialized`.

## Tests

- Names: `test_<fn>_<scenario>`, `testFuzz_<fn>_<property>`, `invariant_<property>`.
- Helpers are `_`-prefixed; the name states the guarantee, no summary block (see `comments`).
- Assertion strings read as requirements in lowercase:
  `assertLe(spent, MAX_SPEND, "must spend at most MAX_SPEND");`
- Reverts are asserted by selector with exact args:
  `vm.expectRevert(abi.encodeWithSelector(InsufficientBalance.selector, 1, 3));`
- Fuzz inputs are `bound(...)` with the bound's reason stated once.
- Fork tests early-return when the RPC env var is absent; never fail the suite for a missing node.

## Indentation

Four spaces. Opening brace on the same line for contracts, functions, and control structures.
`forge fmt` is the formatter; run it before every commit.

Consecutive blocks get one blank line between them — two `if` statements, a guard ladder, a block
followed by one more statement, and the final `return`. Never stack them directly against each
other.
