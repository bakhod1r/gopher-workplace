# A Merge Without a Happens-Before Edge

## Intuition

`total[key] += n` reads, adds and writes — three operations on a structure that has no atomicity at all. With eight workers there is no ordering between one worker's write and the next worker's read, so the Go memory model gives no guarantee about what the second one sees, and the runtime's own map guard turns the overlap into a fatal error. The mutex sitting unused two lines up is the missing edge.

## Approach

1. Take `mu` before touching `total` and release it after the merge loop.
2. Hold it across the whole read-modify-write of every key in the partial map.
3. Do the per-shard `count` call *outside* the lock, so the workers still overlap where it matters.
4. `wg.Wait()` then supplies the final edge between the workers and the caller's read.

## Solution

```go
// Package shardaggregate — Gopher Workplace challenge.
package shardaggregate

import "sync"

// Count returns how many rows one shard holds for the given key space.
type Count func(shard int) map[string]int

// Aggregate fans the row-count query out over every shard and merges the
// per-shard maps into one total. The merge is where the workers meet: each of
// them publishes into the shared map, so the write has to carry the
// happens-before edge the other workers — and the caller — depend on.
//
// Examples:
//
//	Aggregate(2, 4, count) => merged totals over shards 0 and 1
//	Aggregate(0, 4, count) => an empty map
//	Aggregate(8, 1, count) => the same totals, one worker at a time
func Aggregate(shards, workers int, count Count) map[string]int {
	total := make(map[string]int)
	if shards <= 0 {
		return total
	}
	if workers < 1 {
		workers = 1
	}

	queue := make(chan int, shards)
	for shard := 0; shard < shards; shard++ {
		queue <- shard
	}
	close(queue)

	var mu sync.Mutex
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for shard := range queue {
				part := count(shard)

				mu.Lock()
				for key, n := range part {
					total[key] += n
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	return total
}
```

## Walkthrough

- `contended` runs 2,000 shards across 8 workers, each merging 50 keys.
- The lock is held over `count(shard)`, which nobody else touches, and released before the merge — so two workers execute `total[key] += n` on the same bucket at once: the race detector reports it, and the runtime may abort with `concurrent map writes`.
- Even when it survives, updates are lost — the assertion that every key totals exactly 2,000 catches the shortfall.
- Locking around the merge makes each partial map's contribution atomic with respect to the others, and the totals come out exact.

## Pitfalls

- The defect: the lock is held around `count(shard)` — private, per-worker state — while the shared map is merged outside it. Fix: move the critical section onto the merge.
- Locking only the write and reading `total[key]` outside — the increment is still a race.
- Reading a lock as "this loop is synchronised": a mutex only orders the state inside its own critical section.
- Holding the lock across `count(shard)`, which serialises the expensive part and wastes the fan-out.
- Assuming `wg.Wait()` retroactively orders the workers against *each other*; it only orders them against the waiter.
