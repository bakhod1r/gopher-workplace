// Package crawlpool — Gopher Workplace challenge.
package crawlpool

import "sync"

// CrawlAll fetches every URL and returns the total number of bytes fetched.
// The crawler is polite and bounded: at most workers fetches are in flight at
// any instant, however long the frontier is.
//
// Examples:
//
//	CrawlAll([]string{"a", "bb"}, 2, size) => 3
//	CrawlAll(nil, 4, size)                 => 0
//	CrawlAll([]string{"a"}, 0, size)       => 0
func CrawlAll(urls []string, workers int, fetch func(string) int) int {
	if len(urls) == 0 || workers <= 0 {
		return 0
	}

	var mu sync.Mutex
	total := 0
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			bytes := fetch(url)
			mu.Lock()
			total += bytes
			mu.Unlock()
		}(url)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return total
}
