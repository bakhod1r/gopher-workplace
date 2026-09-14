package ratecounterwrapbug

import (
	"testing"
	"time"
)

func TestRateOverAnIncrease(t *testing.T) {
	got, ok := Rate(Sample{0, 100}, Sample{2, 140})
	if !ok || got != 20 {
		t.Errorf("Rate = %v, %v, want 20, true", got, ok)
	}
}

func TestRateOverAnIdleInterval(t *testing.T) {
	got, ok := Rate(Sample{0, 100}, Sample{5, 100})
	if !ok || got != 0 {
		t.Errorf("Rate = %v, %v, want 0, true — an unchanged counter is a rate of zero, not a discarded pair", got, ok)
	}
}

func TestRateAcrossARestartIsDiscarded(t *testing.T) {
	if got, ok := Rate(Sample{0, 5_000_000}, Sample{1, 12}); ok {
		t.Errorf("Rate = %v, %v, want _, false — a counter that went backwards spans a restart", got, ok)
	}
}

func TestRateAcrossARestartReportsNoSpike(t *testing.T) {
	got, _ := Rate(Sample{0, 5_000_000}, Sample{1, 12})
	if got != 0 {
		t.Errorf("Rate = %v, want 0 — subtracting a larger unsigned value wraps to an enormous delta", got)
	}
}

func TestMaxRateIgnoresTheRestart(t *testing.T) {
	series := []Sample{
		{0, 1000}, {1, 1010}, {2, 1030}, // rates 10, 20
		{3, 4},          // restart
		{4, 9}, {5, 12}, // rates 5, 3
	}
	if got := MaxRate(series); got != 20 {
		t.Errorf("MaxRate = %v, want 20 — the restart must not become the peak", got)
	}
}

func TestMaxRateDoesNotAllocate(t *testing.T) {
	series := make([]Sample, 1000)
	for i := range series {
		series[i] = Sample{T: float64(i), Counter: uint64(i) * 3}
	}
	if got := testing.AllocsPerRun(50, func() { MaxRate(series) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — the scan is arithmetic over the scrapes", got)
	}
}

func TestMaxRateScales(t *testing.T) {
	const n = 2_000_000
	series := make([]Sample, n)
	var c uint64
	for i := range series {
		if i%100_000 == 0 {
			c = 0 // the process restarted
		}
		c += 7
		series[i] = Sample{T: float64(i), Counter: c}
	}
	done := make(chan float64, 1)
	go func() { done <- MaxRate(series) }()
	select {
	case got := <-done:
		if got != 7 {
			t.Errorf("MaxRate = %v, want 7 — %d scrapes with restarts must peak at the real rate", got, n)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("MaxRate did not finish %d scrapes in 3s", n)
	}
}
