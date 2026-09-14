package histdynamicbucketbug

import (
	"testing"
	"time"
)

func TestFreshHistogramIsEmpty(t *testing.T) {
	h := New(4)
	if h.Total() != 0 || h.Overflow() != 0 {
		t.Errorf("Total = %d, Overflow = %d, want 0 and 0", h.Total(), h.Overflow())
	}
}

func TestObservePlacesValuesInBuckets(t *testing.T) {
	h := New(4)
	h.Widen(16)
	h.Observe(1)
	h.Observe(5)
	h.Observe(9)
	if h.Count(0) != 1 || h.Count(1) != 1 || h.Count(2) != 1 {
		t.Errorf("counts = %d %d %d, want 1 1 1", h.Count(0), h.Count(1), h.Count(2))
	}
	if h.Overflow() != 0 {
		t.Errorf("Overflow = %d, want 0", h.Overflow())
	}
}

func TestObserveAboveTopBoundOverflows(t *testing.T) {
	h := New(4)
	h.Observe(100)
	if h.Overflow() != 1 || h.Total() != 1 {
		t.Errorf("Overflow = %d, Total = %d, want 1 and 1", h.Overflow(), h.Total())
	}
}

func TestWidenKeepsOverflowLast(t *testing.T) {
	h := New(4)
	for i := 0; i < 5; i++ {
		h.Observe(100)
	}
	h.Widen(64)
	if got := h.Overflow(); got != 5 {
		t.Errorf("Overflow = %d, want 5 — widening must not move the overflow counter into a bounded bucket", got)
	}
}

func TestWidenLeavesNewBucketsEmpty(t *testing.T) {
	h := New(4)
	for i := 0; i < 3; i++ {
		h.Observe(100)
	}
	h.Widen(32)
	for i := range h.Bounds() {
		if h.Count(i) != 0 {
			t.Errorf("Count(%d) = %d, want 0 — a bucket that has just come into existence holds nothing", i, h.Count(i))
		}
	}
	if h.Total() != 3 {
		t.Errorf("Total = %d, want 3 — widening must not lose or duplicate counts", h.Total())
	}
}

func TestWidenAndObserveStayBounded(t *testing.T) {
	done := make(chan *Hist, 1)
	go func() {
		h := New(1)
		h.Widen(1 << 30)
		for i := 0; i < 200000; i++ {
			h.Observe(float64(i % 1024))
		}
		done <- h
	}()
	select {
	case h := <-done:
		if n := len(h.Bounds()); n > 40 {
			t.Errorf("len(Bounds) = %d, want at most 40 — doubling to 2^30 takes ~30 steps", n)
		}
		if len(h.Bounds())+1 != len(h.counts) {
			t.Errorf("len(counts) = %d, want len(bounds)+1 = %d", len(h.counts), len(h.Bounds())+1)
		}
		if h.Total() != 200000 {
			t.Errorf("Total = %d, want 200000", h.Total())
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Widen/Observe did not finish in 3s — widening must take one step per doubling")
	}
}

func TestObserveAllocatesNothing(t *testing.T) {
	h := New(1)
	h.Widen(4096)
	if got := testing.AllocsPerRun(20, func() { h.Observe(3) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — recording a value must not touch the heap", got)
	}
}
