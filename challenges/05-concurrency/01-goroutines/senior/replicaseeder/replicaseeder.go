// Package replicaseeder — Gopher Workplace challenge.
package replicaseeder

import "sync"

// SeedReplicas processes every item concurrently but never runs more than limit of
// them at the same time; the semaphore is the budget for the downstream
// service. A limit below one is treated as one. Results keep input order.
//
// Examples:
//
//	SeedReplicas([]string{"a", "b"}, 1, ok)  => [<nil> <nil>]
//	SeedReplicas([]string{"bad"}, 4, f)      => [errFailed]
//	SeedReplicas(nil, 4, ok)                 => []
func SeedReplicas(replicas []string, limit int, seed func(string) error) []error {
	if limit < 1 {
		limit = 1
	}
	errs := make([]error, len(replicas))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	for i, item := range replicas {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			sem <- struct{}{}
			<-sem
			errs[i] = seed(item)
			// CHANGE CODE ABOVE THIS LINE
		}(i, item)
	}

	wg.Wait()
	return errs
}
