package singleflightherd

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

// warehouse counts rebuilds and makes each one slow enough that concurrent
// callers overlap inside it.
type warehouse struct {
	builds atomic.Int64
}

func (w *warehouse) build() int {
	n := w.builds.Add(1)
	time.Sleep(20 * time.Millisecond)
	return int(n)
}

func TestSequentialCallsRebuild(t *testing.T) {
	var g Group
	var w warehouse

	first := g.Do("q1", w.build)
	second := g.Do("q1", w.build)

	if got := w.builds.Load(); got != 2 {
		t.Fatalf("built %d times for two sequential calls, want 2 — nothing is cached "+
			"here", got)
	}
	if first == second {
		t.Fatalf("both calls returned %d, want two separate rebuilds", first)
	}
}

// TestStampedeCollapsesToOneRebuild is the discriminator: a cache entry has just
// expired and every in-flight request arrives at once.
func TestStampedeCollapsesToOneRebuild(t *testing.T) {
	const callers = 200

	base := runtime.NumGoroutine()

	var g Group
	var w warehouse

	got := make([]int, callers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got[i] = g.Do("q1", w.build)
		}()
	}
	close(start)

	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(waitLimit):
		t.Fatal("the callers never finished")
	}

	if builds := w.builds.Load(); builds != 1 {
		t.Fatalf("%d rebuilds for one expiry — every waiting request hit the warehouse",
			builds)
	}
	for i, v := range got {
		if v != got[0] {
			t.Fatalf("caller %d got %d, caller 0 got %d — concurrent callers must share "+
				"the one rebuild", i, v, got[0])
		}
	}

	settle(t, "the callers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestDifferentKeysAreIndependent keeps the collapsing per key.
func TestDifferentKeysAreIndependent(t *testing.T) {
	const keys, callersPer = 20, 20

	var g Group
	var w warehouse

	var wg sync.WaitGroup
	start := make(chan struct{})
	for k := 0; k < keys; k++ {
		key := string(rune('a' + k))
		for c := 0; c < callersPer; c++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				g.Do(key, w.build)
			}()
		}
	}
	close(start)
	wg.Wait()

	if builds := w.builds.Load(); builds != keys {
		t.Fatalf("built %d times for %d keys, want %d", builds, keys, keys)
	}
}

// TestLaterStampedesRebuildAgain checks the in-flight entry is released.
func TestLaterStampedesRebuildAgain(t *testing.T) {
	const rounds, callers = 5, 50

	var g Group
	var w warehouse

	for round := 0; round < rounds; round++ {
		var wg sync.WaitGroup
		for i := 0; i < callers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				g.Do("q1", w.build)
			}()
		}
		wg.Wait()
	}

	if builds := w.builds.Load(); builds < rounds {
		t.Fatalf("built %d times over %d separate stampedes — a finished rebuild must "+
			"not be reused", builds, rounds)
	}
	if builds := w.builds.Load(); builds > rounds*callers/2 {
		t.Fatalf("built %d times over %d stampedes of %d callers — the collapsing stopped "+
			"working", builds, rounds, callers)
	}
}
