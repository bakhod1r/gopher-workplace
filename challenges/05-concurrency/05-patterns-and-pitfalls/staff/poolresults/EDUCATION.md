# Pool Results

## Intuition

The deadlock is circular and complete. `Run` calls `wg.Wait()` before returning, so the results channel has not reached the caller yet — nobody is receiving. The workers each block on `out <- do(job)` waiting for a receiver, so `wg` never reaches zero, so `Run` never returns, so no receiver ever appears.

Nothing about the wait is wrong except *where* it happens. Moving it into its own goroutine breaks the cycle: `Run` returns the channel immediately, the caller starts receiving, the workers drain, and the closer fires once the last one is done.

That is why the fan-in tail is always written as a goroutine — it is not stylistic, it is what makes the channel usable while the work is still running.

## Approach

1. Move `wg.Wait()` and `close(out)` into their own goroutine.
2. Return `out` immediately.

## Solution

```go
// Wait for the workers, then close the results — off the caller's path, so
// Run can hand the channel back immediately.
go func() {
	wg.Wait()
	close(out)
}()
```

## Walkthrough

- Every wait in the tests is bounded: the failure mode is a deadlock, and the suite must report it rather than reproduce it.
- The empty-jobs case is the one that passes with the bug — no worker ever sends, so `wg.Wait()` returns and the channel closes.
- `TestResultsStreamBeforeTheBatchEnds` states the contract directly: a result must be readable while the batch is still running.
- `TestWideBatchCompletesAndLeavesNothingRunning` checks completeness by summing the results (so duplicates and losses both fail) and settles the goroutine count.
- The dispatcher goroutine is already correct: it closes `in`, which is what lets each worker's `for range in` end and `wg.Done` fire.

## Pitfalls

- Blocking in a constructor that returns a channel — the defect here.
- Buffering `out` to `len(jobs)` instead: it papers over the deadlock, removes the streaming behaviour, and holds the whole result set in memory.
- Closing `out` from the workers: several closers means a `close of closed channel` panic.
- Closing `out` in the dispatcher when the jobs run out: that is "dispatched", not "finished", and the next worker send panics.
