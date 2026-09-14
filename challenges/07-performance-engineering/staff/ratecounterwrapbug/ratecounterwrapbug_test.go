package ratecounterwrapbug

import "testing"

func TestDeltaBelowTheWrap(t *testing.T) {
	c := NewCounter(100)
	if got := c.Delta(150); got != 50 {
		t.Errorf("Delta = %d, want 50", got)
	}
	if got := c.Delta(150); got != 0 {
		t.Errorf("Delta with no change = %d, want 0", got)
	}
}

func TestTotalAccumulates(t *testing.T) {
	c := NewCounter(0)
	c.Delta(10)
	c.Delta(30)
	if got := c.Total(); got != 30 {
		t.Errorf("Total = %d, want 30", got)
	}
}

func TestRate(t *testing.T) {
	c := NewCounter(0)
	if got := c.Rate(200, 4); got != 50 {
		t.Errorf("Rate = %d, want 50", got)
	}
	if got := c.Rate(200, 0); got != 0 {
		t.Errorf("Rate with zero interval = %d, want 0", got)
	}
}

func TestDeltaAcrossTheWrap(t *testing.T) {
	c := NewCounter(0xFFFFFFF0)
	if got := c.Delta(0x0000000F); got != 31 {
		t.Errorf("Delta across the 2^32 wrap = %d, want 31 — the reading rolled over and the subtraction went the wrong way", got)
	}
}

func TestDeltaAtTheExactWrapPoint(t *testing.T) {
	c := NewCounter(0xFFFFFFFF)
	if got := c.Delta(0); got != 1 {
		t.Errorf("Delta from 0xFFFFFFFF to 0 = %d, want 1", got)
	}
}

// Staff dial: drive the register through several full wraps at scale. Every
// step is 1000 events, so the total must be exactly steps*1000 no matter how
// many times the 32-bit register rolls over.
func TestTotalSurvivesManyWraps(t *testing.T) {
	const step = 1000
	const steps = 20_000_000 // 20e9 events, roughly four and a half wraps

	c := NewCounter(0)
	cur := uint32(0)
	for i := 0; i < steps; i++ {
		cur += step
		c.Delta(cur)
	}

	want := uint64(steps) * step
	if got := c.Total(); got != want {
		t.Errorf("Total after %d wraps of the register = %d, want %d — the wrapped deltas were not counted as forward progress", steps*step/(1<<32), got, want)
	}
}
