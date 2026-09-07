// Package orderpanic — Gopher Workplace challenge.
package orderpanic

import (
	"sync"
	"sync/atomic"
)

// PriceOrders prices every order in the batch, splitting the batch into one
// contiguous range per worker. price is third-party code and panics on payloads
// it does not recognise: a poisoned order must cost exactly one result, never
// the rest of the range it happens to sit in.
//
// It returns the prices in order position and the number of orders that
// panicked.
//
// Examples:
//
//	PriceOrders([]string{"a", "bb"}, 1, price)     => [1 2], 0
//	PriceOrders([]string{"boom", "bb"}, 1, price)  => [0 2], 1
//	PriceOrders(nil, 4, price)                     => [], 0
func PriceOrders(orders []string, workers int, price func(string) int) ([]int, int) {
	if len(orders) == 0 || workers <= 0 {
		return nil, 0
	}

	prices := make([]int, len(orders))
	var poisoned int64
	var wg sync.WaitGroup

	chunk := (len(orders) + workers - 1) / workers
	for start := 0; start < len(orders); start += chunk {
		end := start + chunk
		if end > len(orders) {
			end = len(orders)
		}

		wg.Add(1)
		go func(from, to int) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			defer func() {
				if r := recover(); r != nil {
					atomic.AddInt64(&poisoned, 1)
				}
			}()
			for i := from; i < to; i++ {
				prices[i] = price(orders[i])
			}
			// CHANGE CODE ABOVE THIS LINE
		}(start, end)
	}

	wg.Wait()
	return prices, int(poisoned)
}
