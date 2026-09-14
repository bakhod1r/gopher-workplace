# Shard Aggregator

## Intuition

A mutex does not protect a *variable*; it protects an *interval of time*. Anything that touches the shared state outside that interval is unsynchronised, no matter how much locking happens elsewhere in the function. Here the read of `totals[shard]` sits before `Lock`, so two workers can read the same current value, both add their rows to it, and the second store erases the first.

The lesson is sharper than "lost update", because the shared state is a map. A Go map is not merely unsafe to write concurrently — the runtime actively detects concurrent access and throws `concurrent map read and map write`, which no `recover` will save you from. The unlocked read is one half of exactly that pair.

The whole read-modify-write is one indivisible operation, so it belongs in one critical section.

## Approach

1. Take the lock first.
2. Do the read, the addition and the store inside it.
3. Release it — `defer mu.Unlock()` is the version that survives a future `return` in the middle.

## Solution

```go
// Package shardaggregator — Gopher Workplace challenge.
package shardaggregator

import "sync"

// Report is one scanner's partial row count for one shard.
type Report struct {
	Shard string
	Rows  int
}

// AggregateShards merges scanner reports into a per-shard row total. The
// reports are split across workers goroutines, and every report contributes to
// exactly one total.
//
// Examples:
//
//	AggregateShards([]Report{{"eu", 2}, {"eu", 3}}, 2) => map[eu:5]
//	AggregateShards(nil, 4)                            => map[]
//	AggregateShards([]Report{{"us", 1}}, 0)            => map[]
func AggregateShards(reports []Report, workers int) map[string]int {
	totals := make(map[string]int)
	if len(reports) == 0 || workers <= 0 {
		return totals
	}

	var mu sync.Mutex
	add := func(shard string, rows int) {
		mu.Lock()
		defer mu.Unlock()
		totals[shard] += rows
	}

	var wg sync.WaitGroup
	chunk := (len(reports) + workers - 1) / workers
	for start := 0; start < len(reports); start += chunk {
		end := start + chunk
		if end > len(reports) {
			end = len(reports)
		}

		wg.Add(1)
		go func(part []Report) {
			defer wg.Done()
			for _, report := range part {
				add(report.Shard, report.Rows)
			}
		}(reports[start:end])
	}

	wg.Wait()
	return totals
}
```

## Walkthrough

- The small table cases pass with the bug in place. One worker means no overlap; a handful of reports means the window between the unlocked read and the locked write is never hit by a second worker.
- `TestAggregateShardsUnderLoad` runs 200,000 reports through up to 32 workers. Two things go wrong at once: totals come out low because updates are lost, and the unlocked read collides with a locked write, which the runtime may turn into a `concurrent map read and map write` throw.
- Under `-race` the report is immediate and precise — the unsynchronised map read against the write held by another goroutine.
- After the fix, `totals[shard] += rows` executes entirely inside the critical section, so every report lands and the map is never touched by two goroutines at once.

## Pitfalls

- Locking around only the write, which is what the buggy code already does. The read is the half that breaks it.
- Reaching for `sync.RWMutex` and taking `RLock` for the read: a read lock held while another goroutine holds the write lock is exactly what `RWMutex` prevents, but reading under `RLock` and writing under `Lock` in the same operation is still two sections, so the update is still lost.
- Replacing the map with `sync.Map` and calling `Load` then `Store`: goroutine-safe, still a lost update. `sync.Map` has no atomic read-modify-write for this shape.
- Giving each worker its own map and merging at the end — a genuinely good design, but it is a rewrite, not the one-line fix, and the merge still needs the same care.
- Assuming the race is benign because "the totals are only slightly off". A racy map access can crash the process outright.
