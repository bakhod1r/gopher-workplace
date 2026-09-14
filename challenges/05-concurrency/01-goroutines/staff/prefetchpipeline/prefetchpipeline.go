// Package prefetchpipeline — Gopher Workplace challenge.
package prefetchpipeline

import "sync"

// RunPrefetch reads records in pages, hands each page to one of workers
// consumer goroutines, and returns the total weight the consumers computed. A
// page handed to a consumer belongs to that consumer until it is done with it.
//
// Examples:
//
//	RunPrefetch([]string{"a", "bb"}, 1, 2, weigh) => 3
//	RunPrefetch(nil, 8, 4, weigh)                 => 0
//	RunPrefetch(records, 0, 4, weigh)             => 0
func RunPrefetch(records []string, pageSize, workers int, weigh func([]string) int64) int64 {
	if len(records) == 0 || pageSize <= 0 || workers <= 0 {
		return 0
	}

	pages := make(chan []string, workers)
	var total int64
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for page := range pages {
				weight := weigh(page)
				mu.Lock()
				total += weight
				mu.Unlock()
			}
		}()
	}

	// CHANGE CODE BELOW THIS LINE
	page := make([]string, 0, pageSize)
	for _, record := range records {
		page = append(page, record)
		if len(page) == pageSize {
			pages <- page
			page = page[:0]
		}
	}
	if len(page) > 0 {
		pages <- page
	}
	// CHANGE CODE ABOVE THIS LINE

	close(pages)
	wg.Wait()
	return total
}
