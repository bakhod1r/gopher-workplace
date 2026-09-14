// Package sequenceissuer — Gopher Workplace challenge.
package sequenceissuer

import (
	"sync"
	"sync/atomic"
)

// IssueOrderIDs assigns every order in the batch a unique, gap-free sequence
// number. Checkout runs the issuer from many goroutines at once, and the
// warehouse treats a repeated order id as a duplicate shipment.
//
// It returns the ids in order position and the last number issued.
//
// Examples:
//
//	IssueOrderIDs(3, 1) => [1 2 3], 3
//	IssueOrderIDs(0, 4) => [], 0
//	IssueOrderIDs(5, 0) => [], 0
func IssueOrderIDs(orders, workers int) ([]int64, int64) {
	if orders <= 0 || workers <= 0 {
		return nil, 0
	}

	ids := make([]int64, orders)
	var counter int64
	var wg sync.WaitGroup

	chunk := (orders + workers - 1) / workers
	for start := 0; start < orders; start += chunk {
		end := start + chunk
		if end > orders {
			end = orders
		}

		wg.Add(1)
		go func(from, to int) {
			defer wg.Done()
			for i := from; i < to; i++ {
				// CHANGE CODE BELOW THIS LINE
				next := atomic.LoadInt64(&counter) + 1
				atomic.StoreInt64(&counter, next)
				// CHANGE CODE ABOVE THIS LINE
				ids[i] = next
			}
		}(start, end)
	}

	wg.Wait()
	return ids, atomic.LoadInt64(&counter)
}
