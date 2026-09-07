// Package crawlerfrontier — Gopher Workplace challenge.
package crawlerfrontier

import "sync"

// CrawlFrontier processes every item concurrently but never runs more than limit of
// them at the same time; the semaphore is the budget for the downstream
// service. A limit below one is treated as one. Results keep input order.
//
// Examples:
//
//	CrawlFrontier([]string{"a", "b"}, 1, ok)  => [<nil> <nil>]
//	CrawlFrontier([]string{"bad"}, 4, f)      => [errFailed]
//	CrawlFrontier(nil, 4, ok)                 => []
func CrawlFrontier(urls []string, limit int, fetch func(string) error) []error {
	if limit < 1 {
		limit = 1
	}
	errs := make([]error, len(urls))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	for i, item := range urls {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			sem <- struct{}{}
			<-sem
			errs[i] = fetch(item)
			// CHANGE CODE ABOVE THIS LINE
		}(i, item)
	}

	wg.Wait()
	return errs
}
