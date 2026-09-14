# Ledger Transfer Locking

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

A transfer must hold both accounts for its duration, so no reader can catch the money in neither place. Each account carries its own mutex, and `Transfer` takes them in the order the caller supplied: source first, destination second.

The ledger runs for weeks in staging and wedges within minutes of production traffic — always with two goroutines, each holding one account and waiting for the other.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [transferlocks.go](transferlocks.go) so that:

1. A transfer moves the amount and returns `true`, or leaves both balances untouched and returns `false`.
2. Two opposing transfers between the same pair of accounts never deadlock.
3. 100_000 transfers in both directions across every core complete, with money conserved.
4. Both accounts stay locked for the duration of the transfer.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  a=100, b=0, Transfer(a, b, 30)
Output: true; a=70, b=30
```

**Example 2:**

```
Input:  a=10, b=0, Transfer(a, b, 50)
Output: false; balances unchanged
```

**Example 3:**

```
Input:  Transfer(a, a, 40)
Output: true; balance unchanged
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Lock ordering | Deadlock needs a cycle in the "waits for" graph. A total order on locks makes a cycle impossible. |
| 2 | Order by identity, not by role | Source and destination are roles that swap; the account ID does not, which is why it can define the order. |
| 3 | Scale is the trigger | Two goroutines must interleave *just so*; at low traffic that may take weeks, at high traffic minutes. |
| 4 | Self-transfer is a special case | Locking the same mutex twice is a deadlock all by itself — hence the early return. |

## Hint

Write down which mutex each of two opposing transfers holds, and which it wants next.

## Validate

```bash
make verify
```
