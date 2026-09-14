# Nightly Rollup Collector

## Intuition

Every statement here is defensible on its own. Wait for the workers to finish. Close the channel — you must, or `range` never ends. Then read everything out. Read sequentially, it is a perfectly sensible collector.

It only fails because an unbuffered send is not "put a value somewhere"; it is a **rendezvous**. The producer is not finished when it sends — it is finished when somebody *receives*. So `wg.Wait()` is waiting for goroutines that are, every one of them, waiting for the collector that is currently sitting in `wg.Wait()`. Both sides are blocked on the other. Nothing is racing, nothing is wrong with the `WaitGroup`, and the program never moves again.

The structural fix is the standard fan-in shape, and it is worth memorising as a unit: **producers send; a separate goroutine waits and closes; the main goroutine ranges.** Those three roles cannot be collapsed into two without either a deadlock or a premature close.

## Approach

1. Move the wait-and-close into its own goroutine: `go func() { wg.Wait(); close(out) }()`.
2. Range over `out` in the foreground. Now receiving overlaps with sending, so each producer's rendezvous completes and it can reach `wg.Done()`.
3. When the last producer is done, `wg.Wait()` returns in the background goroutine, `close(out)` runs, and the foreground `range` ends.
4. The channel stays unbuffered, so at most one report is in flight — the memory property is preserved.

## Solution

```go
// Package reportcollect — Gopher Workplace challenge.
package reportcollect

import "sync"

// Report is one shard's contribution to the nightly rollup.
type Report struct {
	Shard int
	Rows  int
}

// Collect fans out one goroutine per shard, gathers every report, and returns
// them. The result channel is unbuffered on purpose: reports are large, and
// buffering one per shard would hold the whole fleet's rollup in memory at
// once. Collect must therefore consume reports as they are produced.
//
// Examples:
//
//	Collect([]int{1, 2}, build) => two reports, one per shard
//	Collect(nil, build)         => an empty slice
func Collect(shards []int, build func(shard int) Report) []Report {
	out := make(chan Report)

	var wg sync.WaitGroup
	wg.Add(len(shards))
	for _, s := range shards {
		go func(s int) {
			defer wg.Done()
			out <- build(s)
		}(s)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	reports := make([]Report, 0, len(shards))
	for r := range out {
		reports = append(reports, r)
	}

	return reports
}
```

## Walkthrough

- `collectWithin` runs `Collect` in a goroutine behind a `select` with a timeout, so a deadlock is reported as "Collect did not return … it is waiting for goroutines that are waiting for it" rather than hanging the test binary until the global timeout. Deadlocks must be *asserted*, not waited on.
- The `single_shard` row is the minimal reproduction: one producer, one unbuffered send, and `Collect` parked in `wg.Wait()`. Go's built-in deadlock detector does not fire, because the test's own goroutines are still running — the failure is silent.
- The `no_shards` row passes even under the planted code: with nothing to wait for, `wg.Wait()` returns immediately. A test suite containing only that case would go green.
- `TestEveryShardIsBuiltExactlyOnce` and the sorted checks in `TestCollect` make sure the fix does not lose or duplicate reports — for instance by closing `out` before the last send.
- `TestRepeatedCollectsDoNotLeak` runs 500 rollups and waits for the goroutine count to return to baseline each round, so a fix that leaves producers parked forever is caught even if the collector itself returns.
- `TestWideFanOut` runs 20,000 shards through the same unbuffered channel, demonstrating the streaming property the buffer-free design was chosen for.

## Pitfalls

- **`wg.Wait()` before the receive loop.** The planted defect: a textbook mutual wait.
- **`make(chan Report, len(shards))`.** It removes the deadlock and restores the memory spike the design exists to prevent — passing the tests for the wrong reason at fleet scale.
- **Closing `out` right after the fan-out loop.** The producers then send on a closed channel and the process panics.
- **Never closing and ranging anyway.** The `range` blocks forever once the last report is in.
- **Collecting into a shared slice from the goroutines** with `reports = append(...)` and no channel. Concurrent `append` on one slice is a data race, and `-race` reports it.
- **`wg.Add(1)` inside each goroutine.** The count can be observed as zero before the goroutines are scheduled, so the closer fires early.
- **Assuming the runtime will tell you.** "all goroutines are asleep — deadlock!" only fires when *every* goroutine is blocked; in a real server, and in this test harness, others are running and the stall is invisible.
