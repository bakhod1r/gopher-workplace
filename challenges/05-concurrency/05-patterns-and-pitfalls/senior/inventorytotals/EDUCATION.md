# Warehouse Stock Roll-Up

## Intuition

`totals.Lines++` compiles to load, add, store. Eight workers running that on the same field will regularly interleave: two of them read 41, both write 42, and one line vanishes from the count. Nothing crashes; the stock take is simply short, by a different amount every night.

The clue is right there in the same loop body — `empties` is appended under `mu`, because somebody recognised it as shared state. `totals` is exactly as shared and got no lock.

## Approach

1. Take `mu` around the two accumulator statements.
2. Keep `weigh(c)` outside the critical section: it is the expensive part, and locking it would serialise the pool.
3. Use one mutex for both pieces of shared state — a second mutex would buy nothing here and adds a lock-ordering question nobody needs.

## Solution

```go
// Package inventorytotals — Gopher Workplace challenge.
package inventorytotals

import "sync"

// StockCount is one warehouse's count for a SKU.
type StockCount struct {
	SKU    string
	OnHand int
}

// Totals is the roll-up the stock take reports.
type Totals struct {
	Lines int
	Units int
}

// TotalStock walks the stock-take lines on a pool of workers and folds them
// into one running total. Lines with nothing on hand are recorded separately
// so the warehouse can chase them.
//
// Examples:
//
//	TotalStock([{a 2} {b 3}], 2, weigh) => {2 5}, []
//	TotalStock([{a 0}], 2, weigh)       => {1 0}, ["a"]
//	TotalStock(nil, 2, weigh)           => {0 0}, []
func TotalStock(counts []StockCount, workers int, weigh func(StockCount) int) (Totals, []string) {
	empties := []string{}
	if len(counts) == 0 {
		return Totals{}, empties
	}
	if workers < 1 {
		workers = 1
	}

	var totals Totals
	var mu sync.Mutex

	jobs := make(chan StockCount)
	go func() {
		defer close(jobs)
		for _, c := range counts {
			jobs <- c
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range jobs {
				units := weigh(c)
				if units == 0 {
					mu.Lock()
					empties = append(empties, c.SKU)
					mu.Unlock()
				}
				mu.Lock()
				totals.Lines++
				totals.Units += units
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	sortStrings(empties)
	return totals, empties
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
```

## Walkthrough

- The table cases are too small to interleave reliably; they pass either way. That is why a concurrency defect needs a load case as well as examples.
- `TestTotalStockCountsEveryLine` folds 4 000 lines across eight workers and asserts the exact totals. Without the lock the counts come back short, and `-race` additionally reports the unsynchronised write on `totals`.
- The two critical sections could be merged into one — take the lock once, handle the empty case and the accumulation, unlock. Also correct; the version above keeps the diff to the planted region.

## Pitfalls

- Reaching for `sync/atomic` on a struct: `atomic` works on individual integers, not on a two-field value, so it would mean restructuring the type.
- Locking around `weigh(c)` as well: correct, and the eight workers now run strictly one at a time.
- Making `totals` a channel-fed accumulator: fine as a design, but a rewrite rather than the planted defect.
- Assuming `x++` is atomic because it is one line of Go: line count and instruction count are unrelated.
