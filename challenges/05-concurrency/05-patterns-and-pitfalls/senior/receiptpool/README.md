# Receipt Render Pool

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Checkout renders a PDF receipt for every order in the batch. Rendering is CPU-bound, so a fixed pool of workers pulls order indices off a queue and publishes outcomes on a results channel; the caller collects them into an ordered slice. A template failure fails the whole batch.

The code in [receiptpool.go](receiptpool.go) compiles, returns the right values, and is wrong: after a failed batch the process is left with worker goroutines that never finish. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RenderReceipts` so that:

1. The receipts come back in order, and the first render error is returned with a nil slice.
2. When the collector stops caring about results, the workers and the feeder are shut down and drained — no goroutine outlives the call.
3. An already-finished context returns `ctx.Err()`; an empty batch returns `nil, nil`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RenderReceipts(live ctx, ["a" "b"], 2, render) => ["pdf:a" "pdf:b"], nil
```

**Example 2:**

```
RenderReceipts(live ctx, ["a" "bad-b"], 2, render) => nil, errRender
```

**Example 3:**

```
RenderReceipts(live ctx, nil, 2, render) => nil, nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Early return from a collector** | Returning mid-range leaves every producer blocked on a send nobody will receive. |
| 2 | **Cancel then drain** | Cancelling stops new work; only draining frees a producer already blocked on an unbuffered send. |
| 3 | **Goroutine leaks** | A leaked goroutine holds its whole stack and every value it closed over, for the life of the process. |
| 4 | **Errors as loop state** | Recording the first error and continuing the loop preserves both the error and the shutdown. |

## Hint

Four workers are still holding an outcome they cannot hand over. What does the collector owe them before it walks away?

## Validate

```bash
make verify
go test -race ./...
```
