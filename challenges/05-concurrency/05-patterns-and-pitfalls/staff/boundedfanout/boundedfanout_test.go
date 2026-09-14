package boundedfanout

import (
	"runtime"
	"sync/atomic"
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

// gauge tracks concurrent calls and remembers the peak.
type gauge struct {
	cur  atomic.Int64
	peak atomic.Int64
}

func (g *gauge) enter() {
	n := g.cur.Add(1)
	for {
		peak := g.peak.Load()
		if n <= peak || g.peak.CompareAndSwap(peak, n) {
			return
		}
	}
}

func (g *gauge) leave() { g.cur.Add(-1) }

func items(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestProcessKeepsItemOrder(t *testing.T) {
	for _, n := range []int{0, 1, 100} {
		got := Process(items(n), 4, func(item int) int { return item * 3 })

		if len(got) != n {
			t.Fatalf("n=%d: got %d results, want %d", n, len(got), n)
		}
		for i := range got {
			if want := i * 3; got[i] != want {
				t.Fatalf("n=%d: result %d = %d, want %d", n, i, got[i], want)
			}
		}
	}
}

// TestConcurrencyCeilingHolds is the discriminator: a customer batch far larger
// than the downstream service's ceiling.
func TestConcurrencyCeilingHolds(t *testing.T) {
	const n, limit = 20_000, 8

	base := runtime.NumGoroutine()

	var g gauge
	got := Process(items(n), limit, func(item int) int {
		g.enter()
		runtime.Gosched()
		g.leave()
		return item
	})

	if len(got) != n {
		t.Fatalf("got %d results, want %d", len(got), n)
	}
	if peak := g.peak.Load(); peak > limit {
		t.Fatalf("%d calls were in flight at once against a ceiling of %d — the whole "+
			"batch was launched at once and this service gets throttled", peak, limit)
	}

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestSingleSlotSerialises pins the tightest ceiling.
func TestSingleSlotSerialises(t *testing.T) {
	const n = 2_000

	var g gauge
	Process(items(n), 1, func(item int) int {
		g.enter()
		runtime.Gosched()
		g.leave()
		return item
	})

	if peak := g.peak.Load(); peak > 1 {
		t.Fatalf("%d calls overlapped under a ceiling of 1", peak)
	}
}

// TestGoroutinesStayBoundedDuringTheBatch is the resource ceiling: the process
// must not hold one goroutine per item.
func TestGoroutinesStayBoundedDuringTheBatch(t *testing.T) {
	const n, limit = 50_000, 4

	base := runtime.NumGoroutine()

	var peak atomic.Int64
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if now := int64(runtime.NumGoroutine()); now > peak.Load() {
				peak.Store(now)
			}
			runtime.Gosched()
		}
	}()

	Process(items(n), limit, func(item int) int { return item })
	close(stop)

	if got := peak.Load(); got > int64(base)+int64(limit)+512 {
		t.Fatalf("the process held %d goroutines during the batch (baseline %d, limit "+
			"%d) — one goroutine per item does not survive a customer batch", got, base, limit)
	}

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
