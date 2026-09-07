package creditflow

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

// gauge tracks concurrent entries and remembers the peak.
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

// waitAll runs Wait under a bound so a stalled limiter fails instead of hanging.
func waitAll(t *testing.T, l *Limiter) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		l.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Wait did not return — credits were lost and callers are stuck")
	}
}

func TestDoRunsTheWork(t *testing.T) {
	l := New(2)

	var ran atomic.Int64
	for i := 0; i < 5; i++ {
		l.Do(func() { ran.Add(1) })
	}

	if got := ran.Load(); got != 5 {
		t.Fatalf("ran %d calls, want 5", got)
	}
}

// TestCeilingHoldsUnderLoad is the discriminator: many more callers than
// credits, each holding its credit long enough that an over-admission is
// certain to be observed.
func TestCeilingHoldsUnderLoad(t *testing.T) {
	const limit, callers = 4, 2_000

	base := runtime.NumGoroutine()

	l := New(limit)
	var g gauge

	for i := 0; i < callers; i++ {
		l.Go(func() {
			g.enter()
			runtime.Gosched()
			g.leave()
		})
	}
	waitAll(t, l)

	if peak := g.peak.Load(); peak > limit {
		t.Fatalf("%d calls were inside the upstream at once, limit is %d — a credit was "+
			"handed back more than once", peak, limit)
	}

	settle(t, "the limiter goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestSingleCreditSerialises pins the tightest case: with one credit the calls
// must not overlap at all.
func TestSingleCreditSerialises(t *testing.T) {
	const callers = 500

	l := New(1)
	var g gauge

	for i := 0; i < callers; i++ {
		l.Go(func() {
			g.enter()
			runtime.Gosched()
			g.leave()
		})
	}
	waitAll(t, l)

	if peak := g.peak.Load(); peak > 1 {
		t.Fatalf("%d calls overlapped under a single credit", peak)
	}
}
