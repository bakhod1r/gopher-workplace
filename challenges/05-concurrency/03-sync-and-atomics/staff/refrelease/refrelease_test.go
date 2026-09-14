package refrelease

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
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestRecycleHappensOnTheLastRelease(t *testing.T) {
	cases := []struct {
		name         string
		extraHolders int
	}{
		{"single_holder", 0},
		{"two_holders", 1},
		{"many_holders", 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var recycled atomic.Int64
			b := NewBuffer(func() { recycled.Add(1) })

			for i := 0; i < tc.extraHolders; i++ {
				b.Retain()
			}
			for i := 0; i < tc.extraHolders; i++ {
				b.Release()
				if got := recycled.Load(); got != 0 {
					t.Fatalf("recycled after %d of %d releases", i+1, tc.extraHolders+1)
				}
			}

			b.Release()

			if got := recycled.Load(); got != 1 {
				t.Fatalf("recycled %d times, want 1", got)
			}
			if got := b.Refs(); got != 0 {
				t.Fatalf("Refs() = %d, want 0", got)
			}
		})
	}
}

// TestConcurrentFinalReleasesRecycleOnce is the discriminator: the last two
// holders let go at the same instant, over enough rounds that a double recycle
// is a certainty rather than a possibility.
func TestConcurrentFinalReleasesRecycleOnce(t *testing.T) {
	const rounds = 20_000

	base := runtime.NumGoroutine()

	var recycled atomic.Int64
	for round := 0; round < rounds; round++ {
		b := NewBuffer(func() { recycled.Add(1) })
		b.Retain()

		var wg sync.WaitGroup
		wg.Add(2)
		start := make(chan struct{})
		for i := 0; i < 2; i++ {
			go func() {
				defer wg.Done()
				<-start
				b.Release()
			}()
		}
		close(start)
		wg.Wait()
	}

	if got := recycled.Load(); got != rounds {
		t.Fatalf("recycled %d times over %d buffers — the drop and the zero-check were "+
			"not one step, so a buffer went back to the pool under two owners",
			got, rounds)
	}

	settle(t, "the holders to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestDeepSharingRecyclesExactlyOnce runs the same invariant with many holders
// releasing concurrently.
func TestDeepSharingRecyclesExactlyOnce(t *testing.T) {
	const rounds, holders = 2_000, 16

	var recycled atomic.Int64
	for round := 0; round < rounds; round++ {
		b := NewBuffer(func() { recycled.Add(1) })
		for i := 1; i < holders; i++ {
			b.Retain()
		}

		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < holders; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				b.Release()
			}()
		}
		close(start)
		wg.Wait()

		if got := b.Refs(); got != 0 {
			t.Fatalf("round %d: Refs() = %d, want 0", round, got)
		}
	}

	if got := recycled.Load(); got != rounds {
		t.Fatalf("recycled %d times over %d buffers, want %d", got, rounds, rounds)
	}
}
