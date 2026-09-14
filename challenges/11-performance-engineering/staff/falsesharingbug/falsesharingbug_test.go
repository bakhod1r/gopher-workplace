package falsesharingbug

import (
	"testing"
	"unsafe"
)

func TestSlotsDoNotShareACacheLine(t *testing.T) {
	c := NewCounters(4)
	gap := uintptr(c.Stride()) * unsafe.Sizeof(int64(0))
	if gap < CacheLine {
		t.Errorf("workers are %d bytes apart, want at least %d — adjacent counters share a cache line", gap, CacheLine)
	}
}

func TestCountersAreIndependent(t *testing.T) {
	c := NewCounters(3)
	c.Inc(1)
	c.Inc(1)
	c.Inc(2)
	if c.Get(0) != 0 || c.Get(1) != 2 || c.Get(2) != 1 {
		t.Errorf("counters = %d, %d, %d, want 0, 2, 1", c.Get(0), c.Get(1), c.Get(2))
	}
}

func TestTotalSumsWorkers(t *testing.T) {
	c := NewCounters(2)
	c.Inc(0)
	c.Inc(1)
	c.Inc(1)
	if got := c.Total(); got != 3 {
		t.Errorf("Total = %d, want 3", got)
	}
}

func TestCountAllConcurrent(t *testing.T) {
	if got := CountAll(8, 10000); got != 80000 {
		t.Errorf("CountAll = %d, want 80000", got)
	}
}

func TestSingleWorker(t *testing.T) {
	if got := CountAll(1, 100); got != 100 {
		t.Errorf("CountAll = %d, want 100", got)
	}
}
