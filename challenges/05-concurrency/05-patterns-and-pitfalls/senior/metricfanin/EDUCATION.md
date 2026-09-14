# Shard Metric Fan-In

## Intuition

The whole point of the `wg.Wait(); close(merged)` goroutine is that it, and only it, knows when the fan-in is finished. The collector that ignores it and reads a fixed number of values instead is guessing — and here the guess is "one value per shard", which is right only for the toy case.

Everything else about the code is correct, which is what makes the bug survive review: the producers, the WaitGroup, the closer and the sort are all textbook.

## Approach

1. Replace the counted loop with `for sample := range merged`, which ends exactly when the closer closes the channel.
2. That also fixes the leak: the counted version left every producer with unsent samples blocked forever on `merged <- …`.
3. Leave the sort where it is — fan-in order is scheduler order, so the report still has to be sorted before it is returned.

## Solution

```go
// Package metricfanin — Gopher Workplace challenge.
package metricfanin

import (
	"sort"
	"sync"
)

// MergeShardStats fans several per-shard metric producers into one merged
// stream and returns every rendered sample, sorted so the report does not
// depend on which shard replied first.
//
// Examples:
//
//	MergeShardStats({"a": [1 2]}, render)          => ["a=1" "a=2"]
//	MergeShardStats({"a": [1], "b": [2]}, render)  => ["a=1" "b=2"]
//	MergeShardStats(nil, render)                   => []
func MergeShardStats(shards map[string][]int, render func(shard string, value int) string) []string {
	out := []string{}
	if len(shards) == 0 {
		return out
	}

	merged := make(chan string)

	var wg sync.WaitGroup
	for shard, values := range shards {
		wg.Add(1)
		go func(shard string, values []int) {
			defer wg.Done()
			for _, v := range values {
				merged <- render(shard, v)
			}
		}(shard, values)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	for sample := range merged {
		out = append(out, sample)
	}

	sort.Strings(out)
	return out
}
```

## Walkthrough

- `two_shards_one_sample` passes in both versions: two shards, two samples, and the counted loop happens to read exactly two values. This is the case that lets the defect through code review.
- `one_shard_many_samples` exposes it immediately: one shard means one iteration, so two of the three samples are dropped and their producer is left blocked.
- `TestMergeShardStatsLosesNoSample` merges 400 samples from 8 shards. The broken version returns 8 and fails with a clear count mismatch; the bounded `merge` helper means a wedged run reports a failure instead of hanging.
- `empty_shard_contributes_nothing` is the mirror image: a shard that emits nothing still counts as a source, so the counted loop would block waiting for a sample that never comes.

## Pitfalls

- "Fixing" it by counting total samples up front (`for range allValues`): correct output, but it re-introduces the same fragility the moment a producer can skip a value.
- Dropping the closer goroutine and calling `wg.Wait()` on the caller's goroutine before collecting: the producers block on the unbuffered channel and the whole merge deadlocks.
- Closing `merged` from a producer: the other producers panic on their next send.
- Removing the sort because "the samples arrive in order": they do not — fan-in order is whatever the scheduler chose.
