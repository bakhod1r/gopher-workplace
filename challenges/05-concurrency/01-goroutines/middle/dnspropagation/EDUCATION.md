# DNS Propagation

## Intuition

Two lists, one product: every resolver must answer for every record. That is a two-level tree, and it wants two `WaitGroup`s. The verdict is not a shared boolean — it falls out of the failure list once every goroutine has finished, which removes both the race and the question of who writes it last.

## Approach

1. Declare `mu sync.Mutex`, `stale []string`, `wg sync.WaitGroup`.
2. One goroutine per resolver, capturing the resolver by parameter.
3. Inside, a fresh `inner sync.WaitGroup` and one goroutine per record.
4. A stale lookup locks, appends `resolver+"/"+record`, unlocks; a fresh one returns immediately.
5. `inner.Wait()` closes the resolver body; after `wg.Wait()`, sort, normalise nil, and return `len(stale) == 0`.

## Solution

```go
// Package dnspropagation — Gopher Workplace challenge.
package dnspropagation

import (
	"sort"
	"sync"
)

func CheckPropagation(resolvers, records []string, lookup func(resolver, record string) bool) (bool, []string) {
	var (
		mu    sync.Mutex
		stale []string
		wg    sync.WaitGroup
	)
	for _, resolver := range resolvers {
		wg.Add(1)
		go func(resolver string) {
			defer wg.Done()
			var inner sync.WaitGroup
			for _, record := range records {
				inner.Add(1)
				go func(record string) {
					defer inner.Done()
					if lookup(resolver, record) {
						return
					}
					mu.Lock()
					stale = append(stale, resolver+"/"+record)
					mu.Unlock()
				}(record)
			}
			inner.Wait()
		}(resolver)
	}
	wg.Wait()

	sort.Strings(stale)
	if stale == nil {
		stale = []string{}
	}
	return len(stale) == 0, stale
}
```

## Walkthrough

- `fully_propagated` performs four lookups and never takes the lock; the nil slice is normalised to `[]string{}` and the gate opens.
- `stale_sorted` collects the pairs in whatever order the goroutines finish and sorts them into `[1.1.1.1/api 9.9.9.9/www]` — the resolver name, not the record, orders the report.
- `one_resolver_all_stale` shows both failures coming from the same inner tree, appended under the same lock.
- `no_records` still spawns the resolver goroutine, whose `inner.Wait()` returns at once — zero checks, verdict `true`.
- The call count pins the fan-out at `len(resolvers) * len(records)` lookups exactly.

## Pitfalls

- A shared `converged` boolean written from goroutines: a race the detector will flag, even though every write is `false`.
- Sharing one `WaitGroup` across both levels, so `Wait` can return while records are still resolving.
- Returning `false` for empty input — the deploy would then block forever on a change with nothing to check.
- Building the pair string inside the critical section, which lengthens the lock for no reason.
