# Artifact GC

## Intuition

This tree is different from a fixed product fan-out: the second level does not exist until the first level has done some work. That is fine — `wg.Add` for the inner group happens inside the bucket goroutine, where the key list is already known. The rule that never changes is that a goroutine may not report itself done before its children are.

## Approach

1. Declare the shared state: an `atomic.Int64` for deletions, a mutex plus slice for failures, the outer `WaitGroup`.
2. One goroutine per bucket; `defer wg.Done()` first.
3. Call `list(bucket)` once and range over the result, spawning a delete goroutine per key.
4. A failed delete appends `bucket+"/"+key` under the lock; a successful one bumps the atomic.
5. `inner.Wait()` closes the bucket body; after `wg.Wait()`, sort and normalise the failure slice.

## Solution

```go
// Package artifactgc — Gopher Workplace challenge.
package artifactgc

import (
	"sort"
	"sync"
	"sync/atomic"
)

func CollectGarbage(buckets []string, list func(bucket string) []string, del func(bucket, key string) error) (int, []string) {
	var (
		deleted atomic.Int64
		mu      sync.Mutex
		failed  []string
		wg      sync.WaitGroup
	)
	for _, bucket := range buckets {
		wg.Add(1)
		go func(bucket string) {
			defer wg.Done()
			var inner sync.WaitGroup
			for _, key := range list(bucket) {
				inner.Add(1)
				go func(key string) {
					defer inner.Done()
					if err := del(bucket, key); err != nil {
						mu.Lock()
						failed = append(failed, bucket+"/"+key)
						mu.Unlock()
						return
					}
					deleted.Add(1)
				}(key)
			}
			inner.Wait()
		}(bucket)
	}
	wg.Wait()

	sort.Strings(failed)
	if failed == nil {
		failed = []string{}
	}
	return int(deleted.Load()), failed
}
```

## Walkthrough

- `one_bucket` lists twice-expired npm keys and deletes both; the atomic ends at 2.
- `locked_object` deletes `base:old` and reports `docker/locked` — one bucket, two divergent outcomes, no interference.
- `empty_bucket` calls `list` once, ranges over nil, and `inner.Wait()` returns immediately.
- `mixed_buckets` proves the failure of one bucket's key does not reduce the deletions in the others: two deleted, one reported.
- The two call counters separate the levels: one `list` per bucket, one `del` per listed key.

## Pitfalls

- Calling `list(bucket)` in the loop condition of a hand-written `for i := 0; i < len(list(bucket)); i++` — that re-lists on every iteration.
- Doing the listing in the caller before the fan-out, which serialises the slowest half of the sweep.
- Reusing the outer `WaitGroup` for the deletes, so `Wait` can return with deletions in flight.
- Aborting the bucket on the first failed delete, leaving expired objects behind and the retry list incomplete.
