package ratewindowdivbug

import (
	"math"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

const sec = int64(1_000_000_000)

func TestRatePerSec(t *testing.T) {
	e := []Event{{0}, {1}, {2}, {sec + 5}}
	if got := RatePerSec(e, 0, sec); !near(got, 3) {
		t.Errorf("RatePerSec = %v, want 3 events per second", got)
	}
}

func TestRateScalesWithTheWindow(t *testing.T) {
	e := []Event{{0}, {1}, {2}, {sec + 5}}
	if got := RatePerSec(e, 0, sec/2); !near(got, 6) {
		t.Errorf("RatePerSec = %v, want 6 — three events in half a second", got)
	}
	if got := RatePerSec(e, 0, 2*sec); !near(got, 2) {
		t.Errorf("RatePerSec = %v, want 2 — four events in two seconds", got)
	}
}

func TestHighRate(t *testing.T) {
	e := make([]Event, 0, 1000)
	for i := 0; i < 1000; i++ {
		e = append(e, Event{int64(i) * 1_000_000}) // one per millisecond
	}
	if got := RatePerSec(e, 0, sec); !near(got, 1000) {
		t.Errorf("RatePerSec = %v, want 1000", got)
	}
}

func TestCountIn(t *testing.T) {
	e := []Event{{0}, {50}, {99}, {100}, {250}}
	if got := CountIn(e, 0, 100); got != 3 {
		t.Errorf("CountIn = %d, want 3", got)
	}
	if got := CountIn(e, 100, 200); got != 2 {
		t.Errorf("CountIn = %d, want 2", got)
	}
}

func TestRateGuards(t *testing.T) {
	e := []Event{{0}}
	for _, w := range []int64{0, -5} {
		if got := RatePerSec(e, 0, w); got != 0 {
			t.Errorf("RatePerSec(_, _, %d) = %v, want 0", w, got)
		}
	}
}
