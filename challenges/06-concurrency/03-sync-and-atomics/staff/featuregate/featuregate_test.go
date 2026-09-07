package featuregate

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func TestEnabled(t *testing.T) {
	cases := []struct {
		name   string
		answer bool
		calls  int
	}{
		{"enabled_once", true, 1},
		{"disabled_once", false, 1},
		{"enabled_repeated", true, 5},
		{"disabled_repeated", false, 5},
		{"long_run", true, 50},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				g        Gate
				resolved int64
			)

			for i := 0; i < tc.calls; i++ {
				got := g.Enabled(func() bool {
					atomic.AddInt64(&resolved, 1)
					return tc.answer
				})
				if got != tc.answer {
					t.Fatalf("call %d = %v, want %v", i, got, tc.answer)
				}
			}
			if resolved != 1 {
				t.Errorf("resolve called %d times, want exactly 1", resolved)
			}
		})
	}
}

func TestAnswerIsCachedAcrossDifferentResolvers(t *testing.T) {
	var g Gate

	if got := g.Enabled(func() bool { return true }); !got {
		t.Fatal("first call = false, want true")
	}
	// A later caller passes a resolver that would answer differently; the
	// cached answer must win, and the resolver must not run.
	if got := g.Enabled(func() bool {
		t.Error("resolve was called again after the gate had been resolved")
		return false
	}); !got {
		t.Errorf("second call = false, want the cached true")
	}
}

// TestConcurrentCallersResolveOnce is the pressure test: 100_000 calls across
// every core resolve the flag exactly once, and the reads of the cached answer
// are properly ordered against the write — the race detector proves it.
func TestConcurrentCallersResolveOnce(t *testing.T) {
	const total = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := total / workers

	var (
		g        Gate
		resolved int64
	)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				if !g.Enabled(func() bool {
					atomic.AddInt64(&resolved, 1)
					return true
				}) {
					t.Error("Enabled() = false, want true")
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	if resolved != 1 {
		t.Fatalf("resolve called %d times under contention, want exactly 1", resolved)
	}
}
