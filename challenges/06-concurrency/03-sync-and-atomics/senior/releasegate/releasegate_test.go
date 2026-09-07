package releasegate

import (
	"runtime"
	"sync"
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

func TestGateBasics(t *testing.T) {
	cases := []struct {
		name        string
		release     bool
		wantRelease bool
	}{
		{"closed_gate", false, false},
		{"released_gate", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGate()
			if tc.release {
				g.Release()
			}
			if got := g.Released(); got != tc.wantRelease {
				t.Fatalf("Released() = %v, want %v", got, tc.wantRelease)
			}
		})
	}
}

func TestWaitAfterRelease(t *testing.T) {
	cases := []struct {
		name    string
		workers int
	}{
		{"one_late_worker", 1},
		{"three_late_workers", 3},
		{"eight_late_workers", 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGate()
			g.Release()
			done := make(chan struct{}, tc.workers)
			for i := 0; i < tc.workers; i++ {
				go func() { g.Wait(); done <- struct{}{} }()
			}
			for i := 0; i < tc.workers; i++ {
				select {
				case <-done:
				case <-time.After(3 * time.Second):
					t.Fatalf("only %d of %d workers passed an already-released gate", i, tc.workers)
				}
			}
			if got := g.Passed(); got != int64(tc.workers) {
				t.Errorf("Passed() = %d, want %d", got, tc.workers)
			}
		})
	}
}

// TestReleaseFreesEveryWaiter is the regression test: the whole fleet is
// parked at the barrier when the rollout controller opens it, and all of it
// must proceed.
func TestReleaseFreesEveryWaiter(t *testing.T) {
	const workers = 8
	g := NewGate()

	done := make(chan struct{}, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			g.Wait()
			done <- struct{}{}
		}()
	}
	await(t, func() bool { return g.Waiting() == workers }, "the fleet to park at the barrier")

	g.Release()

	for i := 0; i < workers; i++ {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of %d workers were released; %d still parked at the barrier",
				i, workers, g.Waiting())
		}
	}
	wg.Wait()
	if got := g.Passed(); got != workers {
		t.Errorf("Passed() = %d, want %d", got, workers)
	}
	if got := g.Waiting(); got != 0 {
		t.Errorf("Waiting() = %d, want 0", got)
	}
}
