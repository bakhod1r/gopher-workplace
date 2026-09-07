# Shard Reindex Workers

## Intuition

Every fan-in has the same three-part shape, and all three parts are present here: workers that send, a `WaitGroup` that knows when they have stopped, and a `close` that tells the consumer. The bug is not a missing piece — it is that two of the pieces were put in *separate goroutines*, which destroys the only thing that made them work: their order.

`wg.Wait()` in one goroutine and `close(out)` in another have no ordering relationship at all. Nothing in the memory model connects them. The closer does not wait for anything; it just closes, typically before a single worker has finished. Then the next worker `out <- ...` panics — "send on closed channel" — and takes the process with it.

This is the difference between a channel race and a memory race. A racy read gives you a stale value you might survive; a send on a closed channel is unconditionally fatal, cannot be recovered from at the sender, and is the reason the close discipline is worth memorising: **the goroutine that waits is the goroutine that closes.**

## Approach

1. Keep the workers exactly as they are — `wg.Add(workers)` before the loop, `defer wg.Done()` inside, `for shard := range jobs` so each worker exits when the feed closes.
2. Collapse the two goroutines into one: wait, then close, in a single goroutine, so the close is sequenced after the last `wg.Done()`.
3. Return `out` immediately — the closer goroutine runs in the background while the caller ranges.

## Solution

```go
// Package shardworkers — Gopher Workplace challenge.
package shardworkers

import "sync"

// Result is one shard's reindex outcome.
type Result struct {
	Shard int
	Docs  int
}

// Reindex runs workers goroutines over the shard ids in jobs, sending one
// Result per shard to out and closing out when — and only when — every worker
// has finished. The caller ranges over out, so the close is the signal that the
// reindex is complete.
//
// Examples:
//
//	Reindex(jobs, 4, index) => out receives one Result per shard, then closes
//	Reindex(jobs, 0, index) => workers collapses to 1
func Reindex(jobs <-chan int, workers int, index func(shard int) int) <-chan Result {
	if workers < 1 {
		workers = 1
	}
	out := make(chan Result)

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for shard := range jobs {
				out <- Result{Shard: shard, Docs: index(shard)}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
```

## Walkthrough

- Every table row fails under the planted code, and the empty-feed row shows why the bug is not about volume: with no shards at all the closer still races the workers, and with shards present the first send after the close panics outright.
- `TestCloseHappensAfterEveryResult` runs 5,000 shards through 8 workers with real per-shard work (a busy loop with `runtime.Gosched()`, never a sleep, so it stays deterministic). It counts both the results received *and* the number of times `index` ran, so a close that arrives early is caught either as a short result set or as a panic.
- `collect` uses a bounded wait rather than blocking forever: if the fix removed the close altogether, the test reports "out was never closed" instead of hanging until the timeout.
- `TestScaleAndGoroutineCeiling` drives 100,000 shards through 8 workers and samples `runtime.NumGoroutine()` while receiving. The ceiling is `base + workers + 6`, which rules out spawning a goroutine per shard to dodge the ordering problem.
- `TestNoLeakWhenJobsAreEmpty` repeats an empty run twenty times and checks goroutines return to baseline — a closer goroutine that blocks forever on a `wg` that never reaches zero would show up here.

## Pitfalls

- **`wg.Wait()` and `close(out)` in separate goroutines.** The planted defect. Both statements are individually correct and completely unordered.
- **`close(out)` straight after the worker loop, in `Reindex` itself.** The workers have only just been started; this closes the channel before anything is sent.
- **Blocking `wg.Wait()` in `Reindex` before returning.** With an unbuffered `out` and nobody receiving yet, the workers block on their first send, `Wait` never returns, and the function deadlocks before the caller can range.
- **Closing from a worker** ("the last one out closes"). Every worker thinks it might be last; you need the `WaitGroup` to know, and only one goroutine may close.
- **Closing from the consumer.** The consumer cannot know whether a producer is mid-send, and closing a channel you receive from is always wrong.
- **`recover()` around the send.** You cannot recover a send-on-closed panic into correctness; the message is lost and the design is still broken.
- **`wg.Add(1)` inside each worker goroutine.** The counter can be read as zero before the goroutines are scheduled, so the closer fires immediately — the same failure by a different route.
