package allocratewindowbug

import (
	"math"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-6 }

func TestRateOverOneSecond(t *testing.T) {
	a := MemSample{AtNS: 0, TotalAlloc: 0, HeapAlloc: 0}
	b := MemSample{AtNS: 1e9, TotalAlloc: 1000, HeapAlloc: 1000}
	if got := AllocRate(a, b); !near(got, 1000) {
		t.Errorf("AllocRate = %v, want 1000", got)
	}
}

func TestRateSurvivesACollection(t *testing.T) {
	// 4000 bytes were allocated in the window; the collector freed most of
	// them, so the live heap shrank from 3000 to 500.
	a := MemSample{AtNS: 0, TotalAlloc: 10000, HeapAlloc: 3000}
	b := MemSample{AtNS: 2e9, TotalAlloc: 14000, HeapAlloc: 500}
	if got := AllocRate(a, b); !near(got, 2000) {
		t.Errorf("AllocRate = %v, want 2000 — a shrinking live heap is not a negative allocation rate", got)
	}
}

func TestRateIsNeverAbsurd(t *testing.T) {
	a := MemSample{AtNS: 0, TotalAlloc: 100, HeapAlloc: 1000}
	b := MemSample{AtNS: 1e9, TotalAlloc: 200, HeapAlloc: 10}
	if got := AllocRate(a, b); got < 0 || got > 1e6 {
		t.Errorf("AllocRate = %v, want 100 — an unsigned subtraction wrapped around", got)
	}
}

func TestPeakRatePicksTheBusiestWindow(t *testing.T) {
	samples := []MemSample{
		{AtNS: 0, TotalAlloc: 0, HeapAlloc: 0},
		{AtNS: 1e9, TotalAlloc: 100, HeapAlloc: 100},
		{AtNS: 2e9, TotalAlloc: 5100, HeapAlloc: 50},
		{AtNS: 3e9, TotalAlloc: 5200, HeapAlloc: 60},
	}
	if got := PeakRate(samples); !near(got, 5000) {
		t.Errorf("PeakRate = %v, want 5000", got)
	}
}

func TestOutOfOrderAndEmpty(t *testing.T) {
	a := MemSample{AtNS: 10, TotalAlloc: 100}
	b := MemSample{AtNS: 5, TotalAlloc: 200}
	if got := AllocRate(a, b); got != 0 {
		t.Errorf("AllocRate = %v, want 0 for out-of-order samples", got)
	}
	if got := PeakRate(nil); got != 0 {
		t.Errorf("PeakRate(nil) = %v, want 0", got)
	}
}

func TestLiveHeapDeltaMayBeNegative(t *testing.T) {
	a := MemSample{AtNS: 0, HeapAlloc: 500}
	b := MemSample{AtNS: 1, HeapAlloc: 200}
	if got := LiveHeapDelta(a, b); got != -300 {
		t.Errorf("LiveHeapDelta = %d, want -300", got)
	}
}
