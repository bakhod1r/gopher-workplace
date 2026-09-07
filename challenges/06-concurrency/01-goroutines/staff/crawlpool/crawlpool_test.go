package crawlpool

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func size(url string) int { return len(url) }

func frontier(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("https://example.test/page/%06d", i)
	}
	return out
}

func want(urls []string) int {
	total := 0
	for _, u := range urls {
		total += len(u)
	}
	return total
}

func TestCrawlAll(t *testing.T) {
	cases := []struct {
		name    string
		urls    []string
		workers int
	}{
		{"empty", nil, 4},
		{"no_workers", frontier(8), 0},
		{"single_url", frontier(1), 4},
		{"more_workers_than_urls", frontier(3), 16},
		{"uneven", frontier(101), 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := want(tc.urls)
			if tc.workers <= 0 {
				w = 0
			}
			if got := CrawlAll(tc.urls, tc.workers, size); got != w {
				t.Fatalf("CrawlAll() = %d, want %d", got, w)
			}
		})
	}
}

// TestCrawlAllStaysBounded is the graded constraint: a frontier of 20,000 URLs
// must be crawled by a fixed pool. The fetcher parks every caller until the
// configured number of fetches is in flight, so the peak it records is the real
// concurrency of the crawler — and the goroutine count is sampled from inside.
func TestCrawlAllStaysBounded(t *testing.T) {
	const (
		n       = 20_000
		workers = 8
		slack   = 64
	)

	urls := frontier(n)
	baseline := runtime.NumGoroutine()

	var inflight, peak, peakGoroutines atomic.Int64
	var once sync.Once
	gate := make(chan struct{})

	fetch := func(url string) int {
		now := inflight.Add(1)
		for {
			best := peak.Load()
			if now <= best || peak.CompareAndSwap(best, now) {
				break
			}
		}
		goroutines := int64(runtime.NumGoroutine())
		for {
			best := peakGoroutines.Load()
			if goroutines <= best || peakGoroutines.CompareAndSwap(best, goroutines) {
				break
			}
		}

		if now >= int64(workers) {
			once.Do(func() { close(gate) })
		}
		<-gate

		inflight.Add(-1)
		return len(url)
	}

	if got := CrawlAll(urls, workers, fetch); got != want(urls) {
		t.Fatalf("CrawlAll() = %d, want %d", got, want(urls))
	}
	if got := peak.Load(); got > workers {
		t.Errorf("peak concurrent fetches = %d, want at most %d", got, workers)
	}
	if got := peakGoroutines.Load(); got > int64(baseline+workers+slack) {
		t.Errorf("peak goroutine count = %d, want at most %d — the crawler spawns one goroutine per URL instead of using a pool", got, baseline+workers+slack)
	}
}
