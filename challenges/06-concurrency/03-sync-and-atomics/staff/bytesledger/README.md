# Egress Byte Ledger

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every response adds its size to the egress ledger; the billing job reads the running total from its own goroutine. The request counter uses `atomic.Int64`. The byte total is "just an accumulate" and was left as a plain `+=` on an `int64`.

Invoices are short, by a few tenths of a percent, and the shortfall grows with core count.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [bytesledger.go](bytesledger.go) so that:

1. `Total` equals the sum of every `Add`.
2. `Requests` and `Total` never disagree about how much traffic was served.
3. 100_000 concurrent responses across every core lose nothing and are race-free under `-race`.
4. `Add` stays allocation-free.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  Add(100); Add(50)
Output: Total() = 150, Requests() = 2
```

**Example 2:**

```
Input:  zero value
Output: Total() = 0
```

**Example 3:**

```
Input:  Add(0); Add(10)
Output: Total() = 10, Requests() = 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `+=` is three operations | Load, add, store. Two goroutines interleaving them lose one of the two updates entirely. |
| 2 | Atomicity vs. tearing | Even where the load and store cannot tear, the read-modify-write is not atomic — that is what `atomic.AddInt64` provides. |
| 3 | Mixed access is a race | `Total` already loads atomically; a plain write to the same word is reported by `-race` immediately. |
| 4 | Loss scales with parallelism | One core loses nothing; sixteen lose enough to show up on the invoice. |

## Hint

The line above it uses an atomic. Ask why, and whether the reason stops applying one line down.

## Validate

```bash
make verify
```
