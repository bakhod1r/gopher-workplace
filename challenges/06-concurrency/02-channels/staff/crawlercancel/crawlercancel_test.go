package crawlercancel

import (
	"runtime"
	"strconv"
	"testing"
	"time"
)

func urls(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "https://example.test/" + strconv.Itoa(i)
	}
	return out
}

func fetch(u string) Page { return Page{URL: u, Bytes: len(u)} }

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d: a crawler is blocked on a send nobody will receive", runtime.NumGoroutine(), limit)
}

func TestCrawlFullRun(t *testing.T) {
	cases := []struct {
		name string
		n    int
		buf  int
	}{
		{"single_url", 1, 0},
		{"unbuffered", 50, 0},
		{"buffered", 50, 16},
		{"no_urls", 0, 0},
		{"many_urls", 5000, 64},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			out := make(chan Page, tc.buf)
			done := make(chan struct{})
			go Crawl(urls(tc.n), fetch, done, out)

			count := 0
			for p := range out {
				if want := fetch(p.URL); p.Bytes != want.Bytes {
					t.Errorf("%s: Bytes = %d, want %d", p.URL, p.Bytes, want.Bytes)
				}
				count++
			}
			if count != tc.n {
				t.Errorf("received %d pages, want %d", count, tc.n)
			}
			close(done)
			waitGoroutines(t, base+2)
		})
	}
}

// TestCancelStopsTheCrawl is the contract: the consumer takes a few pages,
// cancels, and stops receiving. The crawler must unwind rather than park on a
// send into a channel nobody is draining.
func TestCancelStopsTheCrawl(t *testing.T) {
	cases := []struct {
		name   string
		n      int
		buf    int
		take   int
		cancel bool
	}{
		{"cancel_unbuffered", 10_000, 0, 5, true},
		{"cancel_small_buffer", 10_000, 4, 5, true},
		{"cancel_immediately", 10_000, 0, 0, true},
		{"cancel_large_buffer", 10_000, 256, 300, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			out := make(chan Page, tc.buf)
			done := make(chan struct{})

			go Crawl(urls(tc.n), fetch, done, out)

			for i := 0; i < tc.take; i++ {
				if _, ok := <-out; !ok {
					t.Fatalf("out closed after %d pages, want at least %d", i, tc.take)
				}
			}
			// The consumer is gone from here on: it cancels and never receives
			// another page.
			close(done)

			waitGoroutines(t, base+2)
		})
	}
}

// TestCancelledCrawlStillClosesOut checks the crawler always closes its output,
// so a consumer that does keep ranging is not left hanging.
func TestCancelledCrawlStillClosesOut(t *testing.T) {
	const n = 5000
	base := runtime.NumGoroutine()
	out := make(chan Page, 8)
	done := make(chan struct{})
	go Crawl(urls(n), fetch, done, out)

	got := 0
	for range out {
		got++
		if got == 10 {
			close(done)
		}
	}
	if got >= n {
		t.Errorf("received %d pages, want fewer than %d — cancellation had no effect", got, n)
	}
	if got < 10 {
		t.Errorf("received %d pages, want at least the 10 taken before cancelling", got)
	}
	waitGoroutines(t, base+2)
}

// TestRepeatedCancellationsDoNotLeak is the resource ceiling: five hundred
// abandoned crawls must not accumulate goroutines.
func TestRepeatedCancellationsDoNotLeak(t *testing.T) {
	const rounds = 500
	base := runtime.NumGoroutine()

	for i := 0; i < rounds; i++ {
		out := make(chan Page)
		done := make(chan struct{})
		go Crawl(urls(1000), fetch, done, out)

		<-out // take exactly one page, then walk away
		close(done)

		if peak := runtime.NumGoroutine(); peak > base+8 {
			t.Fatalf("round %d: %d goroutines live, want <= %d — abandoned crawls are piling up",
				i, peak, base+8)
		}
	}
	waitGoroutines(t, base+2)
}
