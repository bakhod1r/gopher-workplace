package spinflag

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestIsReady(t *testing.T) {
	cases := []struct {
		name string
		mark int
		want bool
	}{
		{"fresh", 0, false},
		{"marked", 1, true},
		{"marked_twice", 2, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var r Readiness
			for i := 0; i < tc.mark; i++ {
				r.Mark()
			}
			if got := r.IsReady(); got != tc.want {
				t.Errorf("IsReady() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAwaitReturnsImmediatelyWhenAlreadyMarked(t *testing.T) {
	var r Readiness
	r.Mark()

	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Await()
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Await did not return although readiness was already marked")
	}
}

// TestWaitersObserveTheMark is the memory-model requirement: workers spinning
// on the flag must observe the mark made by another goroutine. The flag is
// read and written from different goroutines, so the accesses must be
// synchronised — the race detector reports it when they are not.
func TestWaitersObserveTheMark(t *testing.T) {
	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}

	var r Readiness
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			r.Await()
		}()
	}

	r.Mark()

	done := make(chan struct{})
	go func() {
		defer close(done)
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("workers never observed the readiness mark")
	}
}

// TestRepeatedBarriers is the pressure test: 100_000 readiness barriers, each
// with a waiter that must observe the mark.
func TestRepeatedBarriers(t *testing.T) {
	const barriers = 100_000

	for i := 0; i < barriers; i++ {
		r := &Readiness{}
		done := make(chan struct{})
		go func() {
			defer close(done)
			r.Await()
		}()
		r.Mark()
		<-done
	}
}

func TestReadinessChecksAreAllocationFree(t *testing.T) {
	var r Readiness
	r.Mark()
	if allocs := testing.AllocsPerRun(1000, func() { _ = r.IsReady() }); allocs != 0 {
		t.Errorf("IsReady allocates %.1f times per run, want 0", allocs)
	}
}
