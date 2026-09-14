package latencyringcapbug

import (
	"testing"
	"time"
)

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEmptyRing(t *testing.T) {
	r := New(4)
	if r.Len() != 0 || r.Max() != 0 {
		t.Errorf("Len = %d, Max = %d, want 0 and 0", r.Len(), r.Max())
	}
}

func TestAddBelowCapacityKeepsEverything(t *testing.T) {
	r := New(4)
	r.Add(7)
	if !equal(r.Samples(), []int64{7}) {
		t.Errorf("Samples = %v, want [7]", r.Samples())
	}
	r.Add(9)
	if !equal(r.Samples(), []int64{7, 9}) {
		t.Errorf("Samples = %v, want [7 9]", r.Samples())
	}
}

func TestAddDropsOldestWhenFull(t *testing.T) {
	r := New(2)
	r.Add(1)
	r.Add(2)
	r.Add(3)
	if !equal(r.Samples(), []int64{2, 3}) {
		t.Errorf("Samples = %v, want [2 3] — the oldest sample leaves, the newest stays", r.Samples())
	}
	if r.Len() != 2 {
		t.Errorf("Len = %d, want 2 — the window must not exceed its capacity", r.Len())
	}
}

func TestWindowHoldsTheMostRecentSamples(t *testing.T) {
	r := New(3)
	for i := int64(1); i <= 10; i++ {
		r.Add(i)
	}
	if !equal(r.Samples(), []int64{8, 9, 10}) {
		t.Errorf("Samples = %v, want [8 9 10]", r.Samples())
	}
	if r.Max() != 10 {
		t.Errorf("Max = %d, want 10", r.Max())
	}
}

func TestStorageStaysBoundedUnderLoad(t *testing.T) {
	const n = 2000000
	r := New(64)
	done := make(chan struct{}, 1)
	go func() {
		for i := int64(0); i < n; i++ {
			r.Add(i)
		}
		done <- struct{}{}
	}()
	select {
	case <-done:
		if r.Len() != 64 {
			t.Errorf("Len = %d, want 64 after %d samples", r.Len(), n)
		}
		if r.Storage() > 4*r.Cap() {
			t.Errorf("Storage = %d, want at most %d — the ring must not keep every sample ever recorded", r.Storage(), 4*r.Cap())
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%d Adds did not finish in 3s — an unbounded ring copies more on every eviction", n)
	}
}

func TestAddAllocatesNothingInSteadyState(t *testing.T) {
	r := New(128)
	for i := int64(0); i < 1000; i++ {
		r.Add(i)
	}
	if got := testing.AllocsPerRun(50, func() { r.Add(1) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — a full ring reuses its storage", got)
	}
}
