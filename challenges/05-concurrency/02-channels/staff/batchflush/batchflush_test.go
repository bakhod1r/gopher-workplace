package batchflush

import (
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func feed(n int) <-chan int {
	ch := make(chan int, n)
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	return ch
}

// steady sends n records spaced gap apart, then closes.
func steady(n int, gap time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			time.Sleep(gap)
			ch <- i
		}
	}()
	return ch
}

// collect drains the batches under a timeout.
func collect(t *testing.T, ch <-chan []int) [][]int {
	t.Helper()
	done := make(chan [][]int, 1)
	go func() {
		var all [][]int
		for b := range ch {
			all = append(all, b)
		}
		done <- all
	}()
	select {
	case all := <-done:
		return all
	case <-time.After(waitLimit):
		t.Fatal("the batch stream never closed")
		return nil
	}
}

func flatten(batches [][]int) []int {
	var all []int
	for _, b := range batches {
		all = append(all, b...)
	}
	return all
}

func TestFlusherEmitsBySizeAndKeepsOrder(t *testing.T) {
	cases := []struct {
		name        string
		records     int
		size        int
		wantBatches int
	}{
		{"empty", 0, 4, 0},
		{"exact", 8, 4, 2},
		{"tail", 9, 4, 3},
		{"size_one", 3, 1, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := collect(t, Flusher(feed(tc.records), tc.size, time.Hour))

			if len(got) != tc.wantBatches {
				t.Fatalf("got %d batches, want %d", len(got), tc.wantBatches)
			}
			all := flatten(got)
			if len(all) != tc.records {
				t.Fatalf("forwarded %d records, want %d", len(all), tc.records)
			}
			for i, v := range all {
				if v != i {
					t.Fatalf("record %d = %d, want %d — order was lost", i, v, i)
				}
			}
		})
	}
}

// TestSteadyTrafficStillMeetsTheLatencyBound is the discriminator: records
// arrive continuously and never fill a batch, so the only thing that can make
// them leave is the time bound.
func TestSteadyTrafficStillMeetsTheLatencyBound(t *testing.T) {
	const records, size = 100, 1_000
	const gap, every = 2 * time.Millisecond, 20 * time.Millisecond

	base := runtime.NumGoroutine()

	got := collect(t, Flusher(steady(records, gap), size, every))

	all := flatten(got)
	if len(all) != records {
		t.Fatalf("forwarded %d records, want %d", len(all), records)
	}
	for i, v := range all {
		if v != i {
			t.Fatalf("record %d = %d, want %d", i, v, i)
		}
	}

	// ~200ms of traffic against a 20ms bound: a working flusher emits several
	// batches. One batch means nothing left until the stream closed.
	if len(got) < 3 {
		t.Fatalf("got %d batches over %v of steady traffic with a %v flush interval — "+
			"the interval never fired, so records waited for the stream to close",
			len(got), time.Duration(records)*gap, every)
	}

	settle(t, "the flusher to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
