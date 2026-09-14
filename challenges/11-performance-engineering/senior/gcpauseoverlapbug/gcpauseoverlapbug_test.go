package gcpauseoverlapbug

import (
	"math"
	"testing"
)

func TestDisjointPausesAdd(t *testing.T) {
	if got := TotalNS([]Pause{{0, 10}, {20, 25}}); got != 15 {
		t.Errorf("TotalNS = %d, want 15", got)
	}
}

func TestOverlapIsCountedOnce(t *testing.T) {
	if got := TotalNS([]Pause{{0, 10}, {5, 20}}); got != 20 {
		t.Errorf("TotalNS = %d, want 20 — the overlapping 5ns was counted twice", got)
	}
}

func TestNestedPause(t *testing.T) {
	if got := TotalNS([]Pause{{0, 100}, {10, 20}}); got != 100 {
		t.Errorf("TotalNS = %d, want 100", got)
	}
}

func TestTotalNeverExceedsTheWindow(t *testing.T) {
	pauses := []Pause{{0, 50}, {10, 60}, {20, 70}, {30, 80}}
	got := TotalNS(pauses)
	if got != 80 {
		t.Errorf("TotalNS = %d, want 80", got)
	}
	if p := PausePercent(pauses, 100); p > 100 || math.Abs(p-80) > 1e-9 {
		t.Errorf("PausePercent = %v, want 80", p)
	}
}

func TestUnsortedInputAndZeroLength(t *testing.T) {
	if got := TotalNS([]Pause{{20, 25}, {0, 10}, {7, 7}}); got != 15 {
		t.Errorf("TotalNS = %d, want 15", got)
	}
}

func TestLongestAndEmpty(t *testing.T) {
	if got := Longest([]Pause{{0, 10}, {5, 20}}); got != 15 {
		t.Errorf("Longest = %d, want 15", got)
	}
	if got := TotalNS(nil); got != 0 {
		t.Errorf("TotalNS(nil) = %d, want 0", got)
	}
}
