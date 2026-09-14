package ingestpause

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d: the pump never resumed", runtime.NumGoroutine(), limit)
}

// harness runs a pump and counts what comes out of it.
type harness struct {
	in     chan Event
	pause  chan bool
	out    chan Event
	got    atomic.Int64
	result chan int
}

func start(t *testing.T, inBuf int) *harness {
	t.Helper()
	h := &harness{
		in:     make(chan Event, inBuf),
		pause:  make(chan bool),
		out:    make(chan Event),
		result: make(chan int, 1),
	}
	go func() { h.result <- Pump(h.in, h.pause, h.out) }()
	go func() {
		for range h.out {
			h.got.Add(1)
		}
	}()
	return h
}

// waitFor polls until the pump has forwarded n events, failing if it stalls.
func (h *harness) waitFor(t *testing.T, n int64, what string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if h.got.Load() >= n {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%s: %d events forwarded, want %d — the pump stalled", what, h.got.Load(), n)
}

func (h *harness) finish(t *testing.T, want int) {
	t.Helper()
	close(h.in)
	select {
	case n := <-h.result:
		if n != want {
			t.Errorf("Pump returned %d, want %d", n, want)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Pump did not return after in was closed")
	}
}

func TestPumpForwardsWithoutPausing(t *testing.T) {
	cases := []struct {
		name string
		n    int
		buf  int
	}{
		{"single_event", 1, 4},
		{"unbuffered_intake", 200, 0},
		{"buffered_intake", 200, 64},
		{"no_events", 0, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			h := start(t, tc.buf)
			for i := 0; i < tc.n; i++ {
				h.in <- Event{ID: i}
			}
			h.waitFor(t, int64(tc.n), "no pause")
			h.finish(t, tc.n)
			waitGoroutines(t, base+2)
		})
	}
}

// TestResumeRestartsIntake is the contract: pausing stops the flow and
// resuming starts it again.
func TestResumeRestartsIntake(t *testing.T) {
	base := runtime.NumGoroutine()
	h := start(t, 128)

	for i := 0; i < 50; i++ {
		h.in <- Event{ID: i}
	}
	h.waitFor(t, 50, "before pause")

	h.pause <- true  // stop intake
	h.pause <- false // and start it again

	for i := 50; i < 100; i++ {
		h.in <- Event{ID: i}
	}
	h.waitFor(t, 100, "after resume")

	h.finish(t, 100)
	waitGoroutines(t, base+2)
}

// TestManyPauseCycles hammers the switch: every cycle must leave the pump
// forwarding again.
func TestManyPauseCycles(t *testing.T) {
	const cycles, perCycle = 50, 20
	base := runtime.NumGoroutine()
	h := start(t, 1024)

	sent := 0
	for c := 0; c < cycles; c++ {
		h.pause <- true
		h.pause <- false
		for i := 0; i < perCycle; i++ {
			h.in <- Event{ID: sent}
			sent++
		}
		h.waitFor(t, int64(sent), "cycle")
	}

	h.finish(t, sent)
	waitGoroutines(t, base+2)
}

// TestPauseWhileFlowingThenResume pauses in the middle of a live stream and
// checks nothing is lost once intake is restored.
func TestPauseWhileFlowingThenResume(t *testing.T) {
	const n = 5000
	base := runtime.NumGoroutine()
	h := start(t, n+16)

	for i := 0; i < n/2; i++ {
		h.in <- Event{ID: i}
	}
	h.pause <- true
	for i := n / 2; i < n; i++ {
		h.in <- Event{ID: i}
	}
	h.pause <- false

	h.waitFor(t, n, "after resume")
	h.finish(t, n)
	waitGoroutines(t, base+2)
}

// TestScaleAndGoroutineCeiling pumps 100k events across pause cycles with a
// bounded goroutine count.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const n = 100_000
	base := runtime.NumGoroutine()
	h := start(t, 1024)

	go func() {
		for i := 0; i < n; i++ {
			h.in <- Event{ID: i}
			if i%10_000 == 0 {
				h.pause <- true
				h.pause <- false
			}
		}
		close(h.in)
	}()

	deadline := time.Now().Add(20 * time.Second)
	peak := 0
	for h.got.Load() < n {
		if g := runtime.NumGoroutine(); g > peak {
			peak = g
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d events forwarded, want %d — the pump stalled", h.got.Load(), n)
		}
		runtime.Gosched()
	}

	select {
	case got := <-h.result:
		if got != n {
			t.Errorf("Pump returned %d, want %d", got, n)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Pump did not return")
	}
	if limit := base + 6; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d", peak, limit)
	}
	waitGoroutines(t, base+2)
}
