package outliertrimbug

import (
	"math"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestTrimIsSymmetric(t *testing.T) {
	// n=5, 20% trims one sample from each end: 1 and 100 go, [2 3 4] stay.
	if got := TrimmedMean([]float64{1, 2, 3, 4, 100}, 20); !near(got, 3) {
		t.Errorf("TrimmedMean = %v, want 3", got)
	}
}

func TestTrimOnSymmetricData(t *testing.T) {
	// Trimming a symmetric distribution must not move the mean.
	s := []float64{-100, -1, 0, 1, 100}
	if got := TrimmedMean(s, 20); !near(got, 0) {
		t.Errorf("TrimmedMean = %v, want 0 — a symmetric trim leaves a symmetric mean alone", got)
	}
}

func TestTrimRemovesBothExtremes(t *testing.T) {
	s := []float64{0, 10, 10, 10, 1000}
	if got := TrimmedMean(s, 20); !near(got, 10) {
		t.Errorf("TrimmedMean = %v, want 10", got)
	}
}

func TestZeroPctIsThePlainMean(t *testing.T) {
	s := []float64{1, 2, 3, 4, 100}
	if got := TrimmedMean(s, 0); !near(got, 22) {
		t.Errorf("TrimmedMean(0) = %v, want 22", got)
	}
}

func TestTrimGuards(t *testing.T) {
	if got := TrimmedMean(nil, 10); got != 0 {
		t.Errorf("TrimmedMean(nil) = %v, want 0", got)
	}
	if got := TrimmedMean([]float64{1, 2, 3}, 99); got == 0 {
		t.Error("TrimmedMean(99) trimmed everything")
	}
}
