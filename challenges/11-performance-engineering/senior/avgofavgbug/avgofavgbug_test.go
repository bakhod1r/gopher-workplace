package avgofavgbug

import (
	"math"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestOverallWeightsByCount(t *testing.T) {
	// One slow request at 100ms and 999 fast ones at 1ms.
	got := Overall([]Group{{"slow", 100, 1}, {"fast", 1, 999}})
	want := (100*1 + 1*999) / 1000.0
	if !near(got, want) {
		t.Errorf("Overall = %v, want %v — the mean of the means would be 50.5", got, want)
	}
}

func TestOverallEqualCounts(t *testing.T) {
	// With equal counts the weighted mean equals the plain mean.
	got := Overall([]Group{{"a", 10, 5}, {"b", 20, 5}})
	if !near(got, 15) {
		t.Errorf("Overall = %v, want 15", got)
	}
}

func TestOverallSingleGroup(t *testing.T) {
	if got := Overall([]Group{{"only", 42, 7}}); !near(got, 42) {
		t.Errorf("Overall = %v, want 42", got)
	}
}

func TestOverallSkipsEmptyGroups(t *testing.T) {
	got := Overall([]Group{{"a", 10, 4}, {"empty", 9999, 0}, {"b", 20, 4}})
	if !near(got, 15) {
		t.Errorf("Overall = %v, want 15", got)
	}
}

func TestOverallNoRequests(t *testing.T) {
	if got := Overall(nil); got != 0 {
		t.Errorf("Overall(nil) = %v, want 0", got)
	}
	if got := Overall([]Group{{"a", 5, 0}}); got != 0 {
		t.Errorf("Overall = %v, want 0", got)
	}
}
