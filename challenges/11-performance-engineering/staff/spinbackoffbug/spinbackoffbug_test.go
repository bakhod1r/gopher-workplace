package spinbackoffbug

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestAwaitOnAnOpenGateReturnsImmediately(t *testing.T) {
	g := NewGate()
	g.Open()
	if n := g.Await(); n != 0 {
		t.Errorf("Await on an already open gate = %d spins, want 0", n)
	}
}

func TestGateReadyReflectsOpen(t *testing.T) {
	g := NewGate()
	if g.Ready() {
		t.Errorf("Ready on a fresh gate = true, want false")
	}
	g.Open()
	if !g.Ready() {
		t.Errorf("Ready after Open = false, want true")
	}
}

func TestSpinsAccumulate(t *testing.T) {
	g := NewGate()
	g.Open()
	g.Await()
	g.Await()
	if g.Spins() != 0 {
		t.Errorf("Spins = %d, want 0 — an open gate costs no spins", g.Spins())
	}
}

// TestAwaitYieldsToTheOpener is the staff dial. With a single processor a
// waiter that never yields keeps the opener goroutine off the CPU until the
// runtime forcibly preempts it, which costs millions of spins. A waiter that
// backs off lets the opener run almost immediately.
func TestAwaitYieldsToTheOpener(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))

	g := NewGate()
	done := make(chan int64, 1)
	spinning := make(chan struct{})
	go func() {
		close(spinning)
		done <- g.Await()
	}()
	go func() {
		<-spinning
		g.Open()
	}()

	select {
	case spins := <-done:
		if spins > 5000 {
			t.Errorf("Await burned %d spins, want at most 5000 — the wait loop never gives the processor back, so the opener cannot run", spins)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Await did not return within 2s — the spin loop is starving the goroutine that opens the gate")
	}
}

// TestManyWaitersAllWake checks that a crowd of waiters on one processor still
// finishes, and that the recorded spin budget stays bounded.
func TestManyWaitersAllWake(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))

	const waiters = 8
	g := NewGate()
	var wg sync.WaitGroup
	wg.Add(waiters)
	spinning := make(chan struct{}, waiters)
	for i := 0; i < waiters; i++ {
		go func() {
			defer wg.Done()
			spinning <- struct{}{}
			g.Await()
		}()
	}
	go func() {
		for i := 0; i < waiters; i++ {
			<-spinning
		}
		g.Open()
	}()

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("waiters did not all wake within 2s — the spin loop is starving the opener")
	}
	if total := g.Spins(); total > 5000*waiters {
		t.Errorf("Spins = %d, want at most %d — the waiters are burning the processor instead of yielding", total, 5000*waiters)
	}
}

func TestBackoffHelperIsAvailable(t *testing.T) {
	// Backoff must be safe to call at any spin index.
	for i := int64(0); i < 64; i++ {
		Backoff(i)
	}
}
