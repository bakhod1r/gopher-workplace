package slotpool

import (
	"runtime"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestAcquireAndRelease(t *testing.T) {
	cases := []struct {
		name     string
		size     int
		acquires int
		releases int
		wantFree int
	}{
		{"single_slot", 1, 1, 0, 0},
		{"two_slots", 2, 1, 0, 1},
		{"acquire_all", 3, 3, 0, 0},
		{"release_restores", 2, 2, 1, 1},
		{"release_beyond_size", 1, 1, 2, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewPool(tc.size)
			for i := 0; i < tc.acquires; i++ {
				if got := p.Acquire(); got < 0 {
					t.Fatalf("Acquire() #%d = %d, want >= 0", i, got)
				}
			}
			for i := 0; i < tc.releases; i++ {
				p.Release()
			}
			if got := p.Free(); got != tc.wantFree {
				t.Errorf("Free() = %d, want %d", got, tc.wantFree)
			}
		})
	}
}

// TestOneReleaseAdmitsOneWorker is the regression test: Release broadcasts, so
// every parked worker wakes — but only one slot exists, and the rest must go
// back to sleep instead of overdrawing the pool.
func TestOneReleaseAdmitsOneWorker(t *testing.T) {
	const workers = 3
	p := NewPool(0)

	got := make(chan int, workers)
	for i := 0; i < workers; i++ {
		go func() { got <- p.Acquire() }()
	}
	await(t, func() bool { return p.Waiting() == workers }, "all workers to park in Acquire")

	p.Release()

	select {
	case left := <-got:
		if left != 0 {
			t.Fatalf("Acquire() = %d, want 0", left)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no worker was admitted after Release")
	}

	// Only one slot was released, so the other workers must still be parked
	// and the pool must not be overdrawn.
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if f := p.Free(); f < 0 {
			t.Fatalf("Free() = %d: workers took slots that did not exist", f)
		}
		if w := p.Waiting(); w != workers-1 {
			t.Fatalf("Waiting() = %d, want %d: a worker left without a slot", w, workers-1)
		}
		runtime.Gosched()
	}

	for i := 0; i < workers-1; i++ {
		p.Release()
	}
	for i := 0; i < workers-1; i++ {
		select {
		case left := <-got:
			if left < 0 {
				t.Fatalf("Acquire() = %d, want >= 0", left)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of %d workers were admitted", i+1, workers)
		}
	}
	if got := p.Free(); got != 0 {
		t.Errorf("Free() = %d, want 0", got)
	}
}
