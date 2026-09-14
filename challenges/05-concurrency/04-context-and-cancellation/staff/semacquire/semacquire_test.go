package semacquire

import (
	"context"
	"errors"
	"runtime"
	"sync"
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

func TestAcquireAndRelease(t *testing.T) {
	g := NewGate(2)

	for i := 0; i < 2; i++ {
		if err := g.Acquire(context.Background()); err != nil {
			t.Fatalf("Acquire() = %v, want nil", err)
		}
	}
	if got := g.Held(); got != 2 {
		t.Fatalf("Held() = %d, want 2", got)
	}

	g.Release()
	if got := g.Held(); got != 1 {
		t.Fatalf("Held() = %d, want 1", got)
	}
}

// TestQueuedRequestGivesUp is the discriminator: the gate is full and the client
// behind this request times out while queued.
func TestQueuedRequestGivesUp(t *testing.T) {
	g := NewGate(1)
	if err := g.Acquire(context.Background()); err != nil {
		t.Fatalf("Acquire() = %v, want nil", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- g.Acquire(ctx) }()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Acquire() = %v, want Canceled", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("a queued request could not give up — the gate will serve work nobody " +
			"is waiting for")
	}

	if got := g.Held(); got != 1 {
		t.Fatalf("Held() = %d, want 1 — a request that gave up must not hold a slot", got)
	}
}

// TestDeadlineWhileQueued covers the deadline form.
func TestDeadlineWhileQueued(t *testing.T) {
	g := NewGate(1)
	_ = g.Acquire(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- g.Acquire(ctx) }()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Acquire() = %v, want DeadlineExceeded", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("a queued request outlived its deadline")
	}
}

// TestBurstOfAbandonedRequestsDrains applies the pressure: a full gate, a large
// queue behind it, and every queued client giving up at once.
func TestBurstOfAbandonedRequestsDrains(t *testing.T) {
	const queued = 500

	base := runtime.NumGoroutine()

	g := NewGate(1)
	_ = g.Acquire(context.Background())

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	var gaveUp int64
	var mu sync.Mutex
	for i := 0; i < queued; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := g.Acquire(ctx); errors.Is(err, context.Canceled) {
				mu.Lock()
				gaveUp++
				mu.Unlock()
			}
		}()
	}

	time.Sleep(30 * time.Millisecond)
	cancel()

	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(waitLimit):
		t.Fatal("the abandoned requests are still queued for a slot")
	}

	mu.Lock()
	got := gaveUp
	mu.Unlock()
	if got != queued {
		t.Fatalf("%d of %d abandoned requests reported giving up", got, queued)
	}
	if held := g.Held(); held != 1 {
		t.Fatalf("Held() = %d, want 1", held)
	}

	settle(t, "the queued requests to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
