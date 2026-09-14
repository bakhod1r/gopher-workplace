# Thumbnail Farm

## Intuition

A two-level fan-out is just a fan-out whose leaves are themselves fan-outs. The only new rule is that a parent may not report itself finished until its children are finished — so every level owns a `WaitGroup`, and the parent's body ends with a `Wait` on its own children.

## Approach

1. Outer loop: `wg.Add(1)` and a goroutine per asset, taking `asset` as a parameter.
2. Inside, declare a fresh `inner sync.WaitGroup` — it is per-asset, never shared.
3. Inner loop: a goroutine per size that renders, then either adds to the atomic byte total or appends the `"asset@size"` key under the mutex.
4. End the outer body with `inner.Wait()`; the deferred `wg.Done()` fires after it.
5. After `wg.Wait()`, sort the failure keys and normalise nil to `[]string{}`.

## Solution

```go
// Package thumbnailfarm — Gopher Workplace challenge.
package thumbnailfarm

import (
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
)

func GenerateThumbnails(assets []string, sizes []int, render func(asset string, size int) (int, error)) (int, []string) {
	var (
		total  atomic.Int64
		mu     sync.Mutex
		failed []string
		wg     sync.WaitGroup
	)
	for _, asset := range assets {
		wg.Add(1)
		go func(asset string) {
			defer wg.Done()
			var inner sync.WaitGroup
			for _, size := range sizes {
				inner.Add(1)
				go func(size int) {
					defer inner.Done()
					n, err := render(asset, size)
					if err != nil {
						mu.Lock()
						failed = append(failed, asset+"@"+strconv.Itoa(size))
						mu.Unlock()
						return
					}
					total.Add(int64(n))
				}(size)
			}
			inner.Wait()
		}(asset)
	}
	wg.Wait()
	sort.Strings(failed)
	if failed == nil {
		failed = []string{}
	}
	return int(total.Load()), failed
}
```

## Walkthrough

- `one_asset_two_sizes` spawns one outer and two inner goroutines; 100 + 200 bytes land in the atomic counter.
- `one_corrupt_asset` proves the failure of one asset never stops the other: `a.png` still contributes 30 bytes.
- `no_sizes_requested` spawns outer goroutines with empty subtrees — `inner.Wait()` returns immediately, and nothing is rendered.
- The call-count assertion pins the fan-out at exactly `len(assets) * len(sizes)` renders — no duplicates from a mis-scoped loop.

## Pitfalls

- Reusing one `WaitGroup` for both levels: the outer `Wait` can return while inner goroutines are still appending.
- Calling `inner.Wait()` *outside* the outer goroutine — that serialises the assets.
- Guarding the byte total with the same mutex as the slice: correct, but it makes every leaf contend on one lock.
- Building the key with `fmt.Sprint` inside the lock; format the string first, lock last.
