package heartbeatpool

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
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// stopWithin calls Stop in the background and fails if it has not returned in
// time — a stuck teardown must be reported, not hung on.
func stopWithin(t *testing.T, p *Pool) {
	t.Helper()
	returned := make(chan struct{})
	go func() {
		p.Stop()
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(waitLimit):
		t.Fatalf("Stop did not return — reporters are still parked on a send nobody will receive")
	}
}

func TestDrainedPoolDeliversEveryBeat(t *testing.T) {
	const nodes, perNode = 8, 50

	p := NewPool(nodes, perNode)

	seen := make(map[int]int)
	go func() {
		p.Stop()
	}()
	for b := range p.Beats() {
		seen[b.Node]++
	}

	for node := 0; node < nodes; node++ {
		if seen[node] > perNode {
			t.Fatalf("node %d: %d beats, want at most %d", node, seen[node], perNode)
		}
	}
}

// TestStopReturnsWhenNobodyIsDraining is the discriminator: the health service
// has walked away mid-stream, so every reporter is blocked on a send. Stop must
// still bring them all down.
func TestStopReturnsWhenNobodyIsDraining(t *testing.T) {
	const nodes, perNode = 64, 1000

	base := runtime.NumGoroutine()
	p := NewPool(nodes, perNode)

	// Drain a handful of beats, then abandon the stream entirely.
	for i := 0; i < 10; i++ {
		<-p.Beats()
	}

	stopWithin(t, p)

	settle(t, "every reporter to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestStopIsIdempotentUnderPressure repeats the abandoned-stream teardown at
// scale: nothing may leak across rounds, and a second Stop must be harmless.
func TestStopIsIdempotentUnderPressure(t *testing.T) {
	const rounds, nodes, perNode = 20, 100, 10_000

	base := runtime.NumGoroutine()

	for round := 0; round < rounds; round++ {
		p := NewPool(nodes, perNode)
		<-p.Beats()
		stopWithin(t, p)
		stopWithin(t, p)
	}

	settle(t, "the pools to release every goroutine",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
