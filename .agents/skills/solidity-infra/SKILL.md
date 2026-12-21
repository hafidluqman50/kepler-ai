---
name: solidity-infra
description: Structure for a Solidity system — start from one contract holding the business flow, then add a factory, adapter, separate storage, proxy, registry, or lens only when the flow forces it. Use when designing or reviewing a vault, token, marketplace, escrow, factory, or upgradeable contract system.
---

# Solidity contract structure

No service, no repository, no template. **Start with one contract** that implements the business
verbs of the standard. Every other contract is an addition with a trigger — if the trigger is not
present, the extra contract is wrong.

## The core

One contract holds the flow:

- external function = what the standard or the user calls (`deposit`, `withdraw`, `claim`, `list`);
- one internal function per business verb (`_deposit`, `_withdraw`, `_settle`);
- state lives here unless something below forces it out;
- checks first, state second, external call last; one reentrancy guard where an outside call exists.

That is a complete system. An ERC-20, a simple escrow, a single-market vault — one file, done.

## Additions, each with a trigger

| Piece | Add only when | If the trigger is absent |
|---|---|---|
| adapter contract | the flow calls an external protocol you may swap or must isolate — oracle, router, strategy, bridge. A plain `transfer` of the asset is not a trigger | call the token directly from the core |
| strategy / allocator | funds sit outside the core balance, in a market or another protocol | funds stay in the core |
| separate storage (`Storage` struct, library at a fixed slot) | a proxy, beacon, diamond/facets, or two contracts must share the same state | state stays in the core |
| proxy + initializer | upgradeability is a stated requirement | deploy immutable |
| factory / deployer | more than one instance of the same code must exist | deploy one contract |
| registry / book | something must look up instances by id across the system | pass the address in |
| lens / view contract | the read API alone exceeds the core's bytecode | views stay in the core |
| second contract for a flow | the bytecode limit is hit, or the flow must be replaced independently | keep it internal in the core |

Adding a piece also adds: an interface, a deploy step, a storage owner, and a failure mode. That
cost is the reason for the trigger list.

## Derive it from the flow

1. Write the verbs: `deposit`, `withdraw`, `harvest`, `liquidate`.
2. For each verb, list what it reads, what it writes, which outside system it touches, and who may
   call it.
3. The standard fixes the external surface. Do not add a second entry point beside it; use its hooks
   (`_deposit`/`_withdraw`, `maxDeposit`, `beforeWithdraw`) as seams.
4. External protocol call → that is the only adapter candidate. Token `transfer` is not.
5. State shared by two contracts → separate storage. One contract → nothing.
6. Upgradeability required → proxy. Otherwise immutable.
7. Bytecode limit → move a flow into a delegatecall module sharing the same storage base, entry
   keeps thin forwarding stubs.
8. **The number of contracts is an output.** If the answer is one, one is correct.

If the flow cannot be named, the code cannot be placed. Write the flow first; the structure follows.

## Accounting

Whatever the split, one place computes it. Shares, `totalAssets`, debt, and fees are written in a
single function per verb — never recalculated in a view, a hook, and a setter separately.

## No camel

No `XxxUtils.sol`, `VaultHelpers.sol`, or `*Lib` grab bag beside the contract. A step is an internal
function in the core, or a function in the storage library when storage is actually separate. No
interface with one implementation, and no `IVaultRepository` — there is no seam to fake; a test uses
the contract itself or a mock adapter, and an interface exists only for the adapter case above.

## Errors

Custom errors with their values are part of the ABI, so one error per case is correct — not the
single application error type used outside contracts.
