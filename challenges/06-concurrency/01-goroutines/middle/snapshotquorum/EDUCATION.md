# Snapshot Quorum

## Intuition

Shared state is only a problem when it is actually shared. Every snapshot needs a scratch buffer for its replica checksums — so allocate that buffer inside the snapshot's own goroutine. Its replica children write disjoint indices of it, the parent reads it after joining them, and nothing outside that subtree can see it. No mutex, no atomics, no ordering questions.

## Approach

1. Guard `replicas <= 0` and return an empty non-nil slice.
2. `bad := make([]bool, len(snapshots))` for the outer per-index results.
3. Outer goroutine per snapshot: allocate `sums := make([]string, replicas)`.
4. Inner goroutine per replica `r`: `sums[r] = read(snap, r)`.
5. `inner.Wait()`, then compare each entry against `sums[0]`; set `bad[i]` on the first mismatch.
6. After `wg.Wait()`, collect the marked snapshots in index order and sort them.

## Solution

```go
// Package snapshotquorum — Gopher Workplace challenge.
package snapshotquorum

import (
	"sort"
	"sync"
)

func DivergedSnapshots(snapshots []string, replicas int, read func(snapshot string, replica int) string) []string {
	diverged := []string{}
	if replicas <= 0 {
		return diverged
	}

	bad := make([]bool, len(snapshots))
	var wg sync.WaitGroup
	for i, snap := range snapshots {
		wg.Add(1)
		go func(i int, snap string) {
			defer wg.Done()
			sums := make([]string, replicas)
			var inner sync.WaitGroup
			for r := 0; r < replicas; r++ {
				inner.Add(1)
				go func(r int) {
					defer inner.Done()
					sums[r] = read(snap, r)
				}(r)
			}
			inner.Wait()
			for _, s := range sums {
				if s != sums[0] {
					bad[i] = true
					return
				}
			}
		}(i, snap)
	}
	wg.Wait()

	for i, isBad := range bad {
		if isBad {
			diverged = append(diverged, snapshots[i])
		}
	}
	sort.Strings(diverged)
	return diverged
}
```

## Walkthrough

- `one_diverged` reads `snap-2` from three replicas; replica 1 returns a different checksum, so the comparison loop trips on the second element.
- `single_replica_always_agrees` compares `sums[0]` with itself — one replica cannot disagree, even when the reader is told to tear it.
- `result_sorted` marks two snapshots in input order `z-snap, a-snap` and sorts them to `[a-snap z-snap]`.
- `zero_replicas_reads_nothing` never calls `read`, which the zero call count proves.
- The call-count assertion equals `len(snapshots) * replicas` — every replica read exactly once.

## Pitfalls

- Allocating `sums` outside the outer loop, which makes all snapshots share one buffer and race.
- Comparing checksums inside the replica goroutine, where the other replicas' results do not exist yet.
- Marking divergence with an append under a mutex — it works, but then the result order depends on scheduling and needs the sort anyway.
- Treating `replicas <= 0` as "read once", which silently changes the verifier's contract.
