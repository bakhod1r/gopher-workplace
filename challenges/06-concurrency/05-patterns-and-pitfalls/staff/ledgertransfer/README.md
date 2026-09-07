# Two Transfers, Two Orders, One Deadlock

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Ledger accounts are locked individually so unrelated transfers run in parallel. Every transfer takes the source lock, then the destination lock — a rule that is followed everywhere and is still not a rule at all. Once a day, two transfers between the same pair of accounts in opposite directions wedge the ledger until it is restarted.

The code in [ledgertransfer.go](ledgertransfer.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Transfer` so that:

1. Both accounts are locked for the whole transfer.
2. The two locks are taken in an order that every caller agrees on, whatever the direction of the transfer.
3. A transfer larger than the balance returns `ErrInsufficientFunds` and moves nothing.
4. Opposite-direction transfers between the same pair complete and preserve the total.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Transfer(a, b, 50, nil)
Output: nil, 50 moved
```

**Example 2:**

```
Input:  Transfer(a, b, opening+1, nil)
Output: ErrInsufficientFunds, nothing moved
```

**Example 3:**

```
Input:  Transfer(a, b, 1) and Transfer(b, a, 1) at the same instant
Output: both complete, total preserved
```

_Explanation:_ no ordering cycle exists.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lock ordering** | Deadlock needs a cycle in the wait-for graph; a global order on locks makes a cycle impossible. |
| 2 | **Ordering by identity** | Any total order works — account ID, address, index — as long as everyone uses the same one. |
| 3 | **Direction-dependent code** | "Source first" is not an order: it is two different orders, one per direction. |

## Hint

Write down the lock sequence for `Transfer(a, b)` and for `Transfer(b, a)`. Now look for a cycle.

## Validate

```bash
make verify
go test -race ./...
```
