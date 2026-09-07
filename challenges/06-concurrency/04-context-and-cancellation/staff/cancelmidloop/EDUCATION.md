# Cancel Mid-loop

## Intuition

Go's cancellation is cooperative. Closing `ctx.Done()` does not preempt anything — it makes a fact available for whoever chooses to look. A loop that looks once, before it starts, has honoured the contract for exactly one instant and then committed itself to the entire batch.

For a reindex over a million documents that turns "cancel" into "please finish first", which defeats the reason the operator pressed it: the cluster is already overloaded, or the mapping is already wrong.

The fix is a check per iteration. `ctx.Err()` is the right probe for CPU-bound work — it is a cheap atomic read, not a channel operation — and returning the count processed so far is what lets the job be resumed rather than restarted.

## Approach

1. Move the check inside the loop, before each document.
2. Return the running count together with `ctx.Err()`.
3. Keep returning `nil` when the batch completes.

## Solution

```go
done := 0
for _, doc := range docs {
	if err := ctx.Err(); err != nil {
		return done, err
	}
	apply(doc)
	done++
}

if err := ctx.Err(); err != nil {
	return done, err
}
return done, nil
```

## Walkthrough

- The completion and already-cancelled tests pass with the bug, which is why a defect like this survives review: both obvious cases behave.
- `TestCancelStopsTheRunPromptly` cancels from inside `apply` at document 100 and allows a small overshoot (`cancelAt+16`) rather than demanding exactness — the point is bounded reaction, not a precise stopping index.
- The lower bound (`got >= cancelAt`) rejects a "fix" that stops too eagerly or miscounts.
- `TestDeadlineStopsALongRun` is the resource ceiling: 20 million documents with a 50ms deadline, run under a bounded wait so an unresponsive loop fails instead of hanging.
- `ctx.Err()` returns `Canceled` or `DeadlineExceeded`, and both are asserted separately, so the cause survives the return.

## Pitfalls

- Checking cancellation only at entry — the defect here.
- `select { case <-ctx.Done(): … default: }` per iteration: correct, and heavier than `ctx.Err()` in a tight loop.
- Checking every N iterations to save time: reasonable for very hot loops, but N must be small enough to bound the overshoot — and `ctx.Err()` is already a single atomic load.
- Returning 0 alongside the error: the caller then cannot resume, and re-runs work that was already done.
