package shutdownbarrier

import (
	"runtime"
	"sync"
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
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// releaseWithin calls Release under a hard bound.
func releaseWithin(t *testing.T, b *Barrier) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		b.Release()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Release never returned — it is waiting for a worker to take the signal")
	}
}

func TestWaitBlocksUntilRelease(t *testing.T) {
	b := NewBarrier()

	through := make(chan struct{})
	go func() {
		b.Wait()
		close(through)
	}()

	select {
	case <-through:
		t.Fatal("a worker got through a barrier that had not been released")
	case <-time.After(20 * time.Millisecond):
	}

	releaseWithin(t, b)

	select {
	case <-through:
	case <-time.After(waitLimit):
		t.Fatal("the worker was not released")
	}
}

// TestReleaseFreesEveryWaiter is the discriminator: the whole fleet is at the
// barrier when the shutdown signal arrives.
func TestReleaseFreesEveryWaiter(t *testing.T) {
	const workers = 1_000

	base := runtime.NumGoroutine()

	b := NewBarrier()

	var waiting, through atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			waiting.Add(1)
			b.Wait()
			through.Add(1)
		}()
	}
	settle(t, "every worker to reach the barrier",
		func() bool { return waiting.Load() == workers })

	releaseWithin(t, b)

	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(waitLimit):
		t.Fatalf("%d of %d workers were released — the rest are still at the barrier and "+
			"the shutdown never finishes", through.Load(), workers)
	}

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestLateArrivalsPassThrough covers the workers that reach the barrier after it
// was released.
func TestLateArrivalsPassThrough(t *testing.T) {
	b := NewBarrier()
	releaseWithin(t, b)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			b.Wait()
		}
	}()

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("a worker that arrived after the release is still waiting")
	}
}

// TestReleaseIsIdempotent covers the repeated signal.
func TestReleaseIsIdempotent(t *testing.T) {
	b := NewBarrier()

	releaseWithin(t, b)
	releaseWithin(t, b)

	done := make(chan struct{})
	go func() {
		b.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the barrier stopped letting workers through after a second Release")
	}
}
