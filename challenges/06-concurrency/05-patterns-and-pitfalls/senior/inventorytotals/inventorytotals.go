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
				// CHANGE CODE BELOW THIS LINE
				totals.Lines++
				totals.Units += units
				// CHANGE CODE ABOVE THIS LINE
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
