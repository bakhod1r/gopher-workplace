package fanoutcancelbug

import (
	"sync/atomic"
	"testing"
	"time"
)

func seq(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestFindsAMatch(t *testing.T) {
	got, ok := FindFirst([]int{5, 6, 7}, 2, func(v int) bool { return v == 6 })
	if !ok || got != 6 {
		t.Errorf("FindFirst = %d, %v, want 6, true", got, ok)
	}
}

func TestNoMatch(t *testing.T) {
	got, ok := FindFirst(seq(1000), 4, func(v int) bool { return v < 0 })
	if ok || got != 0 {
		t.Errorf("FindFirst = %d, %v, want 0, false", got, ok)
	}
}

func TestEmptyInput(t *testing.T) {
	if Any(nil, 4, func(int) bool { return true }) {
		t.Errorf("Any over no items = true, want false")
	}
}

func TestExhaustiveCountIsUnaffected(t *testing.T) {
	if got := CountMatches(seq(100), func(v int) bool { return v%2 == 0 }); got != 50 {
		t.Errorf("CountMatches = %d, want 50", got)
	}
}

func TestStopsWorkOnceTheAnswerIsKnown(t *testing.T) {
	const n = 200000
	const budget = 20000
	var calls int64
	done := make(chan struct{})
	var got int
	var ok bool
	go func() {
		defer close(done)
		got, ok = FindFirst(seq(n), 4, func(v int) bool {
			atomic.AddInt64(&calls, 1)
			return v == 0
		})
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("FindFirst did not return within 2s")
	}
	if !ok || got != 0 {
		t.Fatalf("FindFirst = %d, %v, want 0, true", got, ok)
	}
	if c := atomic.LoadInt64(&calls); c > budget {
		t.Errorf("pred was called %d times for an answer found at item 0, want at most %d of %d — the workers kept draining the queue after the search was decided", c, budget, n)
	}
}

func TestAnyStopsEarlyToo(t *testing.T) {
	const n = 200000
	const budget = 20000
	var calls int64
	done := make(chan struct{})
	var ok bool
	go func() {
		defer close(done)
		ok = Any(seq(n), 8, func(v int) bool {
			atomic.AddInt64(&calls, 1)
			return v < 4
		})
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Any did not return within 2s")
	}
	if !ok {
		t.Fatalf("Any = false, want true")
	}
	if c := atomic.LoadInt64(&calls); c > budget {
		t.Errorf("pred was called %d times, want at most %d of %d — cancellation never reached the workers", c, budget, n)
	}
}
