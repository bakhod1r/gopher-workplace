package donereturn

import (
	"context"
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
	}
	t.Fatalf("timed out waiting for %s", what)
}

func feed(n int) <-chan int {
	ch := make(chan int, n)
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	return ch
}

// runWorker calls Worker in the background under a hard bound.
func runWorker(t *testing.T, ctx context.Context, jobs <-chan int, do func(int)) int {
	t.Helper()
	done := make(chan int, 1)
	go func() { done <- Worker(ctx, jobs, do) }()
	select {
	case n := <-done:
		return n
	case <-time.After(waitLimit):
		t.Fatal("Worker never returned — a cancelled worker holds its pool slot forever")
		return 0
	}
}

func TestWorkerDrainsTheStream(t *testing.T) {
	for _, n := range []int{0, 1, 500} {
		applied := 0
		got := runWorker(t, context.Background(), feed(n), func(int) { applied++ })
		if got != n || applied != n {
			t.Fatalf("n=%d: processed %d (applied %d), want %d", n, got, applied, n)
		}
	}
}

// TestCancelledWorkerReturns is the discriminator: work is still queued when the
// worker is cancelled.
func TestCancelledWorkerReturns(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	jobs := make(chan int, 10)
	for i := 0; i < 10; i++ {
		jobs <- i
	}

	applied := 0
	got := runWorker(t, ctx, jobs, func(int) { applied++ })

	if got > 10 {
		t.Fatalf("processed %d jobs, want at most 10", got)
	}
	if applied != got {
		t.Fatalf("processed %d but applied %d", got, applied)
	}
}

// TestCancelDuringWorkStopsThePool applies the pressure: a pool of workers on a
// never-ending stream must all give their slots back when the shutdown starts.
func TestCancelDuringWorkStopsThePool(t *testing.T) {
	const workers = 200

	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())

	jobs := make(chan int)
	go func() {
		for i := 0; ; i++ {
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	done := make(chan int, workers)
	for i := 0; i < workers; i++ {
		go func() { done <- Worker(ctx, jobs, func(int) {}) }()
	}

	time.Sleep(20 * time.Millisecond)
	cancel()

	for i := 0; i < workers; i++ {
		select {
		case <-done:
		case <-time.After(waitLimit):
			t.Fatalf("worker %d never returned after the shutdown started", i)
		}
	}

	settle(t, "the pool to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
