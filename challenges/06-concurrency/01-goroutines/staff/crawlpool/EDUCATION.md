# Crawl Pool

## Intuition

"Goroutines are cheap" is true and routinely misapplied. Cheap means a few kilobytes of stack and a scheduler slot — multiply by a 20,000-item frontier and you have hundreds of megabytes of stacks, a run queue the scheduler has to shuffle, and 20,000 simultaneous connections to a site that asked you not to.

The `workers` parameter is the tell: the function accepts a concurrency limit and then never uses it. The fix is to invert the structure. Instead of one goroutine per item, start exactly `workers` goroutines and feed them items through a channel. The channel is the backlog; its consumers are the ceiling.

## Approach

1. Make a queue channel of URLs.
2. Start `workers` goroutines, each `range`-ing over the queue and fetching.
3. Send every URL into the queue from the caller's goroutine — the send blocks naturally when all workers are busy, which is the backpressure.
4. `close(queue)` when the frontier is exhausted; each worker's `range` ends, `Done` fires, and `Wait` returns.

## Solution

```go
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

	queue := make(chan string)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range queue {
				bytes := fetch(url)
				mu.Lock()
				total += bytes
				mu.Unlock()
			}
		}()
	}

	for _, url := range urls {
		queue <- url
	}
	close(queue)

	wg.Wait()
	return total
}
```

## Walkthrough

- The table cases pass with the bug in place, because a frontier of 101 URLs produces 101 goroutines and nobody notices 101 of anything.
- `TestCrawlAllStaysBounded` makes the concurrency observable: the fetcher parks every caller on a gate until `workers` fetches are in flight at once, then releases them all. The peak it records is therefore the crawler's real concurrency, measured rather than timed.
- The buggy version spawns 20,000 goroutines; the goroutine count sampled from inside the fetcher is orders of magnitude above the pool size, and the assertion says so.
- The pooled version keeps exactly eight fetches in flight. The eighth one closes the gate, everyone proceeds, and the queue feeds the next eight. The peak is exactly `workers`, and `NumGoroutine` never leaves the baseline plus the pool.
- Correctness is untouched: every URL is sent into the queue exactly once, and `close` guarantees each worker's loop ends exactly once.

## Pitfalls

- Adding a `workers`-sized semaphore channel but still writing `go func()` per URL. In-flight work is then bounded and goroutines are not — 20,000 stacks, mostly parked on the semaphore.
- Forgetting `close(queue)`: every worker blocks forever on the empty channel and `Wait` never returns.
- Closing the queue inside a worker, so a second worker sends on a closed channel and the process panics.
- Buffering the queue to `len(urls)` "for speed", which restores the unbounded memory the pool was meant to remove and destroys the backpressure the blocking send gives you for free.
- Sizing the pool from `runtime.NumCPU()` when the work is network-bound. The right limit here is a politeness budget, not a CPU count — which is exactly why it is a parameter.
