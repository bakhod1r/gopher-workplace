# The Batch That Shutdown Forgot

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Samples are batched before they go to the metrics backend, which bills per request. The batcher drains cleanly on shutdown — `Close` even waits for the background goroutine. Yet every deploy loses a handful of samples per instance, and nobody can find where they go.

The code in [metricsbatcher.go](metricsbatcher.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*Batcher).run` so that:

1. Every sample handed to `Add` reaches the backend, in order.
2. Full batches hold exactly `size` samples.
3. Shutdown flushes the partial batch still in hand, if any.
4. `Close` returns only after the drain is complete.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Add 8 samples, size 4, Close
Output: batches of 4 and 4
```

**Example 2:**

```
Input:  Add 9 samples, size 4, Close
Output: batches of 4, 4 and 1
```

_Explanation:_ the remainder is flushed by the drain.

**Example 3:**

```
Input:  Add 0 samples, Close
Output: no batch at all
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Drain completeness** | A drain that stops at the last *full* unit is not a drain. |
| 2 | **Channel close as a signal** | `range` over a closed channel ends — that is where the shutdown path begins, not ends. |
| 3 | **Batch remainders** | `n % size` samples are always in hand at an arbitrary shutdown; at scale that is every deploy. |

## Hint

`Close` really does wait for the run loop. Ask what the run loop still holds when its `range` ends.

## Validate

```bash
make verify
go test -race ./...
```
