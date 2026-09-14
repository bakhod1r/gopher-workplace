package spanbuffer

import (
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func feed(n int, buf int) <-chan Span {
	ch := make(chan Span, buf)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- Span{TraceID: "t-" + strconv.Itoa(i), Millis: int64(i)}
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

// tracker records how many exports are in flight and the high-water mark.
type tracker struct {
	inFlight atomic.Int64
	peak     atomic.Int64
	count    atomic.Int64
	mu       sync.Mutex
	seen     map[string]int
}

func newTracker() *tracker {
	return &tracker{seen: make(map[string]int)}
}

func (tr *tracker) export(s Span) {
	n := tr.inFlight.Add(1)
	for {
		p := tr.peak.Load()
		if n <= p || tr.peak.CompareAndSwap(p, n) {
			break
		}
	}
	// Give any other export a chance to overlap with this one.
	runtime.Gosched()
	tr.mu.Lock()
	tr.seen[s.TraceID]++
	tr.mu.Unlock()
	tr.count.Add(1)
	tr.inFlight.Add(-1)
}

func TestExportDeliversEverything(t *testing.T) {
	cases := []struct {
		name   string
		n      int
		buf    int
		window int
	}{
		{"single_span", 1, 0, 4},
		{"unbuffered_feed", 50, 0, 4},
		{"buffered_feed", 50, 16, 4},
		{"window_one", 30, 4, 1},
		{"window_clamped", 30, 4, 0},
		{"window_negative", 30, 4, -3},
		{"window_wider_than_input", 5, 0, 32},
		{"empty_feed", 0, 0, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			tr := newTracker()
			Export(feed(tc.n, tc.buf), tr.export, tc.window)

			if got := int(tr.count.Load()); got != tc.n {
				t.Fatalf("exported %d spans, want %d", got, tc.n)
			}
			tr.mu.Lock()
			defer tr.mu.Unlock()
			if len(tr.seen) != tc.n {
				t.Errorf("%d distinct spans exported, want %d", len(tr.seen), tc.n)
			}
			for i := 0; i < tc.n; i++ {
				id := "t-" + strconv.Itoa(i)
				if tr.seen[id] != 1 {
					t.Errorf("span %q exported %d times, want 1", id, tr.seen[id])
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestWindowIsNeverExceeded is the contract the collector depends on: however
// many spans arrive, no more than window exports may overlap.
func TestWindowIsNeverExceeded(t *testing.T) {
	cases := []struct {
		name   string
		n      int
		window int
	}{
		{"window_1", 2000, 1},
		{"window_4", 5000, 4},
		{"window_16", 20000, 16},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := newTracker()
			Export(feed(tc.n, 64), tr.export, tc.window)

			if got := int(tr.count.Load()); got != tc.n {
				t.Fatalf("exported %d spans, want %d", got, tc.n)
			}
			if peak := int(tr.peak.Load()); peak > tc.window {
				t.Errorf("peak concurrent exports = %d, want <= %d — the window is not being held", peak, tc.window)
			}
			if peak := tr.peak.Load(); peak < 1 {
				t.Errorf("peak concurrent exports = %d, want at least 1", peak)
			}
		})
	}
}

// TestGoroutineCeilingAtScale pushes 100k spans through a window of 8. The
// number of live goroutines must track the window, not the input.
func TestGoroutineCeilingAtScale(t *testing.T) {
	const n, window = 100_000, 8
	base := runtime.NumGoroutine()

	var peak atomic.Int64
	var count atomic.Int64
	sample := func(s Span) {
		if count.Add(1)%512 == 0 {
			g := int64(runtime.NumGoroutine())
			for {
				p := peak.Load()
				if g <= p || peak.CompareAndSwap(p, g) {
					break
				}
			}
		}
	}

	Export(feed(n, 256), sample, window)

	if got := count.Load(); got != n {
		t.Fatalf("exported %d spans, want %d", got, n)
	}
	if limit := int64(base + window + 6); peak.Load() > limit {
		t.Errorf("peak goroutines = %d, want <= %d — a goroutine per span is not a window", peak.Load(), limit)
	}
	waitGoroutines(t, base+2)
}

// TestSlowConsumerHoldsSteady models backpressure: a deliberately slow exporter
// must not let work pile up beyond the window.
func TestSlowConsumerHoldsSteady(t *testing.T) {
	const n, window = 5000, 3
	tr := newTracker()

	slow := func(s Span) {
		// Simulated work: busy, never sleeping, so the test stays deterministic.
		for i := 0; i < 200; i++ {
			runtime.Gosched()
		}
		tr.export(s)
	}

	base := runtime.NumGoroutine()
	Export(feed(n, 8), slow, window)

	if got := int(tr.count.Load()); got != n {
		t.Fatalf("exported %d spans, want %d", got, n)
	}
	if peak := int(tr.peak.Load()); peak > window {
		t.Errorf("peak concurrent exports = %d, want <= %d under backpressure", peak, window)
	}
	waitGoroutines(t, base+2)
}
