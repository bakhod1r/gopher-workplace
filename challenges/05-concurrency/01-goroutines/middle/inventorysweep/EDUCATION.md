# Inventory Sweep

## Intuition

The tempting shape is `result[w.Name] += n` straight from the bin goroutines. Go's map is not safe for concurrent writes — not even to different keys — and the failure is a hard `fatal error`, not a recoverable panic. The fix is the same one that solves most of these: give every goroutine a private destination, then assemble.

## Approach

1. `totals := make([]atomic.Int64, len(warehouses))` — one counter per input row, not per name.
2. Outer goroutine per warehouse; inner `sync.WaitGroup` declared inside it.
3. Inner goroutine per bin: `totals[i].Add(int64(count(w.Name, bin)))`.
4. `inner.Wait()` ends the outer body, so the deferred `wg.Done()` covers the whole subtree.
5. After `wg.Wait()`, loop over the warehouses in order and `out[w.Name] += int(totals[i].Load())`.

## Solution

```go
// Package inventorysweep — Gopher Workplace challenge.
package inventorysweep

import (
	"sync"
	"sync/atomic"
)

type Warehouse struct {
	Name string
	Bins []string
}

func SweepWarehouses(warehouses []Warehouse, count func(warehouse, bin string) int) map[string]int {
	totals := make([]atomic.Int64, len(warehouses))
	var wg sync.WaitGroup
	for i, w := range warehouses {
		wg.Add(1)
		go func(i int, w Warehouse) {
			defer wg.Done()
			var inner sync.WaitGroup
			for _, bin := range w.Bins {
				inner.Add(1)
				go func(bin string) {
					defer inner.Done()
					totals[i].Add(int64(count(w.Name, bin)))
				}(bin)
			}
			inner.Wait()
		}(i, w)
	}
	wg.Wait()

	out := map[string]int{}
	for i, w := range warehouses {
		out[w.Name] += int(totals[i].Load())
	}
	return out
}
```

## Walkthrough

- `two_warehouses` runs two outer goroutines with one and two inner ones; `ber` sums `len("B12") + len("B3") = 5`.
- `duplicate_names_summed` keeps two separate slots during the sweep and merges them in the assembly loop — the reason the slots are indexed by row, not by name.
- `empty_warehouse` spawns an outer goroutine whose `inner.Wait()` returns immediately; the key still appears with a 0.
- `many_bins` puts 100 goroutines on one slot, which is where a plain `int` field would lose counts.
- `no_warehouses` returns the empty literal map — non-nil, so the caller can write into it.

## Pitfalls

- Writing the result map from inside the goroutines: `fatal error: concurrent map writes`, which `recover` cannot catch.
- Pre-creating the map keys and "only writing your own key" — still a concurrent map write, still fatal.
- Copying an `atomic.Int64` (e.g. `t := totals[i]`), which `go vet` flags as a copy of a `noCopy` type.
- Assembling the map before `wg.Wait()`, which reads counters that bins are still adding to.
