// Package cachewarmer — Gopher Workplace challenge.
package cachewarmer

import "sync"

// WarmCache processes every item concurrently but never runs more than limit of
// them at the same time; the semaphore is the budget for the downstream
// service. A limit below one is treated as one. Results keep input order.
//
// Examples:
//
//	WarmCache([]string{"a", "b"}, 1, ok)  => [<nil> <nil>]
//	WarmCache([]string{"bad"}, 4, f)      => [errFailed]
//	WarmCache(nil, 4, ok)                 => []
func WarmCache(keys []string, limit int, warm func(string) error) []error {
	if limit < 1 {
		limit = 1
	}
	errs := make([]error, len(keys))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	for i, item := range keys {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			sem <- struct{}{}
			<-sem
			errs[i] = warm(item)
			// CHANGE CODE ABOVE THIS LINE
		}(i, item)
	}

	wg.Wait()
	return errs
}
