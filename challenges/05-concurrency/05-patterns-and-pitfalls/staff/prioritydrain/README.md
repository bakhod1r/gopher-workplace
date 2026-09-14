# The Backfill That Never Runs

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Two queues share one drain: interactive work on the high queue, backfill on the low one. The scheduler serves high first, which is correct on a quiet system and has been fine for a year. During a replay — when the high queue is never empty for even one iteration — the backfill queue makes no progress at all, for hours.

The code in [prioritydrain.go](prioritydrain.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Serve` so that:

1. One slot in every `LowEvery` goes to the low queue whenever it has work.
2. An empty queue never wastes its slot: the other queue is used instead.
3. The drain stops early only when both queues are empty.
4. Under saturation of both queues, exactly `budget / LowEvery` low jobs are served.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Serve(saturated high, filled low, 100_000)
Output: 75_000 high, 25_000 low
```

**Example 2:**

```
Input:  Serve(empty high, filled low, 8)
Output: 0 high, 8 low
```

_Explanation:_ an unused high slot falls through to low.

**Example 3:**

```
Input:  Serve(4 high, 4 low, budget 4)
Output: 3 high, 1 low
```

_Explanation:_ the fourth slot is the low queue's.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Starvation vs deadlock** | Nothing is blocked and nothing is lost — one class of work simply never gets a turn. |
| 2 | **Fair scheduling** | Fairness has to be a positive rule; "prefer A" degenerates to "only A" the moment A is saturated. |
| 3 | **Load-dependent behaviour** | The defect is invisible at low load, which is the only load a test usually applies. |

## Hint

Nothing here blocks and nothing is dropped. Ask what the low queue's share is when `take(high)` never fails.

## Validate

```bash
make verify
go test -race ./...
```
