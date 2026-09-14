package orderbookpair

import (
	"runtime"
	"sync"
	"testing"
)

func TestSpread(t *testing.T) {
	cases := []struct {
		name   string
		quotes [][2]int64
		want   int64
	}{
		{"zero_value", nil, 0},
		{"single_quote", [][2]int64{{100, 110}}, 10},
		{"newest_quote_wins", [][2]int64{{100, 110}, {2000, 2001}}, 1},
		{"zero_spread", [][2]int64{{500, 500}}, 0},
		{"large_prices", [][2]int64{{1 << 40, 1<<40 + 3}}, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var b Book
			for _, q := range tc.quotes {
				b.Quote(q[0], q[1])
			}
			if got := b.Spread(); got != tc.want {
				t.Errorf("Spread() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestSpreadNeverSeesAMismatchedPair is the pressure test: the feed goroutine
// alternates between two quotes 100_000 times, each with a spread of 10, while
// every other core prices against the book. A reader that observes the bid of
// one quote with the ask of the other computes a spread that never existed.
func TestSpreadNeverSeesAMismatchedPair(t *testing.T) {
	const quotes = 100_000

	readers := runtime.GOMAXPROCS(0)
	if readers < 2 {
		readers = 2
	}

	var b Book
	b.Quote(100, 110)

	start := make(chan struct{})
	stop := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(readers)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			<-start
			for {
				select {
				case <-stop:
					return
				default:
				}
				if got := b.Spread(); got != 10 {
					t.Errorf("Spread() = %d, want 10 — bid and ask came from different quotes", got)
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < quotes; i++ {
			if i%2 == 0 {
				b.Quote(1_000_000, 1_000_010)
			} else {
				b.Quote(100, 110)
			}
		}
		close(stop)
	}()

	close(start)
	wg.Wait()
}

func TestSpreadIsAllocationFree(t *testing.T) {
	var b Book
	b.Quote(100, 110)
	if allocs := testing.AllocsPerRun(1000, func() { _ = b.Spread() }); allocs != 0 {
		t.Errorf("Spread allocates %.1f times per run, want 0", allocs)
	}
}
