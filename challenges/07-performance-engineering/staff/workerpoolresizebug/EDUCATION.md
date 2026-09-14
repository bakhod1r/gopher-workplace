# The Resize That Only Adds

## Intuition

`p.workers = p.workers[:0]` drops the pool's stop channels. The goroutines those channels belonged to are still parked in their `select`, still pulling jobs off the queue, and now unreachable — nothing will ever close their stop channel. Every resize therefore adds `n` workers and retires none, so `Live` becomes the sum of every size ever requested.

## Approach

1. Recognise that clearing the handle slice is bookkeeping, not shutdown.
2. `stopAll` already does the real thing: close every stop channel, clear the slice, and wait on the `WaitGroup` until the workers have actually exited.
3. Call it before the loop that starts the new workers, still under `p.mu`. Workers never take `p.mu`, so waiting under the lock cannot deadlock.

## Solution

```go
p.stopAll()
```

## Walkthrough

`Resize(4)` starts four workers and records four stop channels. `Resize(1)` with the bug truncates the slice, forgets those four, and starts one more: `Live` reports 5 where the caller asked for 1. Repeating the autoscaler's sizes 2, 5, 3, 8, 1, 4 gives 2, 7, 10, 18, 19, 23 live goroutines.

`Shutdown` then makes the leak fatal. It closes only the stop channels still in the slice — the one worker from the last resize — and calls `p.wg.Wait()`, which counts every worker ever started. The four orphans never exit, so `Wait` never returns; the test's two-second guard turns that into a failure instead of a hung run.

With `p.stopAll()` in place, each resize closes the previous generation's channels, waits for those goroutines to return, and only then starts the new ones. `Live` tracks the requested size exactly, and `Shutdown` returns immediately with `Live` at 0.

## Pitfalls

- Starting only the difference (`for i := len(p.workers); i < n; i++`): it fixes growth and does nothing for shrink, and the counter still only goes up.
- Closing the stop channels without `p.wg.Wait()`: `Live` then dips below the requested size for a moment and the old workers can still steal a job from the queue after the resize claims to be done.
- Calling `p.wg.Wait()` first and closing afterwards: nothing has been asked to stop yet, so the wait never returns.
