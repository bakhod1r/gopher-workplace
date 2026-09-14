package deployfence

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

func TestRunWaitsForEveryStep(t *testing.T) {
	for _, n := range []int{0, 1, 2, 8} {
		var f Fence
		var ran atomic.Int64
		steps := make([]Step, n)
		for i := range steps {
			steps[i] = func() { ran.Add(1) }
		}
		f.Run(steps...)
		if got := ran.Load(); got != int64(n) {
			t.Fatalf("n=%d: ran %d steps, want %d", n, got, n)
		}
		if got := f.Completed(); got != int64(n) {
			t.Fatalf("n=%d: Completed() = %d, want %d", n, got, n)
		}
	}
}

// TestSlowStepsAreStillFenced is the discriminator: the steps do not finish
// instantly, so a fence that stops waiting too early returns while work is
// still in flight.
func TestSlowStepsAreStillFenced(t *testing.T) {
	const steps = 64

	var f Fence
	var ran atomic.Int64
	all := make([]Step, steps)
	for i := range all {
		all[i] = func() {
			time.Sleep(time.Millisecond)
			ran.Add(1)
		}
	}

	f.Run(all...)

	if got := ran.Load(); got != steps {
		t.Fatalf("Run returned with %d/%d steps finished — the fence let the next "+
			"wave start on top of a running one", got, steps)
	}
	if got := f.Completed(); got != steps {
		t.Fatalf("Completed() = %d, want %d — Run returned before every step had "+
			"finished reporting itself", got, steps)
	}
}

// TestWideWaveIsFencedAndLeavesNoGoroutines applies the scale pressure: a wave
// of 50_000 steps must be fully drained on return, repeatedly, with the
// goroutine count back where it started.
func TestWideWaveIsFencedAndLeavesNoGoroutines(t *testing.T) {
	const steps = 50_000

	base := runtime.NumGoroutine()

	for round := 0; round < 4; round++ {
		var f Fence
		var ran atomic.Int64
		all := make([]Step, steps)
		for i := range all {
			all[i] = func() { ran.Add(1) }
		}

		f.Run(all...)

		if got := ran.Load(); got != steps {
			t.Fatalf("round %d: Run returned with %d/%d steps finished", round, got, steps)
		}
		if got := f.Completed(); got != steps {
			t.Fatalf("round %d: Completed() = %d, want %d", round, got, steps)
		}
	}

	settle(t, "the wave goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
