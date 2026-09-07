# Balance Gate

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Payout workers wait until the treasury float can actually cover them. Settlements arrive in dribs and drabs, and a compliance freeze can halt everything independently of the balance. Every state change broadcasts, because the treasury cannot know which waiting payout a given deposit unblocks.

The code in [balancegate.go](balancegate.go) compiles and pays out correctly whenever the money is already there. Park a large payout, settle a small amount, and the float goes negative. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Payout` so that:

1. A payout is released only when the treasury is unfrozen **and** the balance covers it.
2. A wake-up that does not satisfy both conditions sends the worker back to sleep.
3. The balance never goes negative.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewTreasury(100).Payout(40)   => 60
```

**Example 2:**

```
payout of 100 parks on an empty float; Settle(10); Settle(20)   => still parked
```

**Example 3:**

```
frozen treasury with 100; Payout(40) parks; Unfreeze()   => 60
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Cond.Wait` in a loop** | Waking means "re-check", never "proceed" — especially with a compound predicate. |
| 2 | **Partial progress** | A settlement can move the state without satisfying any waiter; the loop absorbs that. |
| 3 | **Compound predicates** | Both halves must be re-evaluated; satisfying one is not enough. |
| 4 | **Bounded waits in tests** | Early release is caught inside a deadline window, so failures are messages. |

## Hint

`Settle(10)` broadcasts. What does a waiter needing 100 know when it wakes up?

## Validate

```bash
make verify
go test -race ./...
```
