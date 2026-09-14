package flushtail

import (
	"runtime"
	"strconv"
	"testing"
	"time"
)

// spooler streams n records and closes. It deliberately does not pre-fill the
// buffer: a real producer is still writing while the flusher runs.
func spooler(n, buf int) <-chan Record {
	ch := make(chan Record, buf)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- Record{Seq: int64(i + 1), Body: "rec-" + strconv.Itoa(i)}
		}
	}()
	return ch
}

// steadySpooler streams n records whose bodies are preallocated, so the only
// allocations the budget can see are the ones FlushAll itself adds.
func steadySpooler(n, buf int) <-chan Record {
	ch := make(chan Record, buf)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- Record{Seq: int64(i + 1), Body: "rec"}
		}
	}()
	return ch
}

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d", runtime.NumGoroutine(), limit)
}

func TestFlushAll(t *testing.T) {
	cases := []struct {
		name string
		n    int
		buf  int
	}{
		{"single_record_unbuffered", 1, 0},
		{"single_record_buffered", 1, 8},
		{"few_unbuffered", 10, 0},
		{"few_buffered", 10, 4},
		{"empty_stream", 0, 0},
		{"empty_stream_buffered", 0, 8},
		{"buffer_larger_than_stream", 5, 64},
		{"many_records", 5000, 32},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			got := FlushAll(spooler(tc.n, tc.buf))

			if len(got) != tc.n {
				t.Fatalf("flushed %d records, want %d", len(got), tc.n)
			}
			for i, r := range got {
				if r.Seq != int64(i+1) {
					t.Errorf("record %d: Seq = %d, want %d", i, r.Seq, i+1)
				}
				if want := "rec-" + strconv.Itoa(i); r.Body != want {
					t.Errorf("record %d: Body = %q, want %q", i, r.Body, want)
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestNoRecordIsLost is the durability statement: a write-ahead flush that
// returns early has silently lost acknowledged writes.
func TestNoRecordIsLost(t *testing.T) {
	for _, buf := range []int{0, 1, 16, 256} {
		t.Run("buffer_"+strconv.Itoa(buf), func(t *testing.T) {
			const n = 10_000
			got := FlushAll(spooler(n, buf))
			if len(got) != n {
				t.Fatalf("flushed %d records, want %d — the tail of the stream was dropped", len(got), n)
			}
			var sum int64
			for _, r := range got {
				sum += r.Seq
			}
			if want := int64(n) * int64(n+1) / 2; sum != want {
				t.Errorf("sequence total = %d, want %d", sum, want)
			}
		})
	}
}

// TestFlushWaitsForTheProducer proves the flush is driven by the close and not
// by whatever happens to be buffered: the producer is released only after
// FlushAll is already running.
func TestFlushWaitsForTheProducer(t *testing.T) {
	const n = 1000
	ch := make(chan Record, 8)
	release := make(chan struct{})

	go func() {
		defer close(ch)
		<-release // nothing is buffered until the flusher is under way
		for i := 0; i < n; i++ {
			ch <- Record{Seq: int64(i + 1), Body: "rec-" + strconv.Itoa(i)}
		}
	}()

	done := make(chan []Record, 1)
	go func() { done <- FlushAll(ch) }()
	close(release)

	select {
	case got := <-done:
		if len(got) != n {
			t.Fatalf("flushed %d records, want %d", len(got), n)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("FlushAll did not return")
	}
}

// TestScaleAndGoroutineCeiling flushes 100k records with no extra goroutines
// and a bounded allocation budget.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const n = 100_000
	base := runtime.NumGoroutine()

	got := FlushAll(spooler(n, 256))
	if len(got) != n {
		t.Fatalf("flushed %d records, want %d", len(got), n)
	}
	for _, i := range []int{0, n / 2, n - 1} {
		if got[i].Seq != int64(i+1) {
			t.Errorf("record %d: Seq = %d, want %d", i, got[i].Seq, i+1)
		}
	}
	if peak := runtime.NumGoroutine(); peak > base+2 {
		t.Errorf("goroutines = %d, want <= %d — flushing must not spawn per record", peak, base+2)
	}
	waitGoroutines(t, base+2)
}

// TestAllocationBudget grades the flush: growth of the result slice only, no
// per-record allocation.
func TestAllocationBudget(t *testing.T) {
	const n = 4096
	avg := testing.AllocsPerRun(10, func() {
		FlushAll(steadySpooler(n, 128))
	})
	// channel + goroutine + the doubling growth of a 4096-entry slice.
	if limit := 40.0; avg > limit {
		t.Errorf("%.0f allocations per run for %d records, want <= %.0f", avg, n, limit)
	}
}
