# Ledger Reconciliation Fan-In

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

Nightly reconciliation compares the bank statement feed against the internal book. The two feeds arrive at different speeds from different systems, so they are read concurrently and merged into one pass. Anything seen on both sides is reconciled; the rest goes to the exceptions report.

## Task

Implement the stubbed function in [ledgerreconcile.go](ledgerreconcile.go) so that:

1. Both feeds are consumed concurrently — neither may be drained to completion before the other is touched.
2. An ID seen on both sides is reported once, however often it repeats.
3. The result is sorted ascending, and `nil` when nothing reconciles.
4. The pass ends only when both feeds are closed and drained.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  bank: t1,t2  book: t2,t3
Output: [t2]
```

**Example 2:**

```
Input:  bank: t1  book: t1
Output: [t1]
```

**Example 3:**

```
Input:  bank: t1  book: t2
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Fan-in with a tag | Merging loses the source, so each forwarded value carries which feed it came from. |
| 2 | `wg.Wait()` then `close` | Two senders means neither may close the merged channel; a third goroutine closes it once both are done. |
| 3 | Drain on the caller | The caller must `range` the merged channel while the forwarders run, or the whole thing deadlocks. |
| 4 | Sequential aggregation | Once merged, one goroutine owns both maps — the concurrency is over and the logic is ordinary code. |

## Hint

Forward `{id, bank bool}` from both feeds into one channel. `wg.Wait()`-and-close in a third goroutine, `range` the merged channel into two sets, then intersect and `sort.Strings`.

## Validate

```bash
make verify
```
