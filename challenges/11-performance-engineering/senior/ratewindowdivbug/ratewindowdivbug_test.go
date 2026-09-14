package ratewindowdivbug

import (
	"testing"
	"time"
)

func TestPerSecondWholeSeconds(t *testing.T) {
	if got := PerSecond(300, 2*time.Second); got != 150 {
		t.Errorf("PerSecond = %v, want 150 — events per second, not per nanosecond", got)
	}
}

func TestPerSecondSubSecondWindow(t *testing.T) {
	if got := PerSecond(50, 500*time.Millisecond); got != 100 {
		t.Errorf("PerSecond = %v, want 100", got)
	}
}

func TestPerSecondLongWindow(t *testing.T) {
	if got := PerSecond(600, time.Minute); got != 10 {
		t.Errorf("PerSecond = %v, want 10", got)
	}
}

func TestPerSecondNoEvents(t *testing.T) {
	if got := PerSecond(0, time.Second); got != 0 {
		t.Errorf("PerSecond = %v, want 0", got)
	}
}

func TestPerSecondZeroWindow(t *testing.T) {
	if got := PerSecond(5, 0); got != 0 {
		t.Errorf("PerSecond = %v, want 0", got)
	}
}
