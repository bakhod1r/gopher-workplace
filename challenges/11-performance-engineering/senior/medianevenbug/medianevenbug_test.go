package medianevenbug

import (
	"math"
	"reflect"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestMedianOddCount(t *testing.T) {
	if got := Median([]float64{3, 1, 2}); !near(got, 2) {
		t.Errorf("Median = %v, want 2", got)
	}
}

func TestMedianEvenCount(t *testing.T) {
	if got := Median([]float64{1, 2, 3, 4}); !near(got, 2.5) {
		t.Errorf("Median = %v, want 2.5 — the mean of the two middle samples", got)
	}
	if got := Median([]float64{10, 20}); !near(got, 15) {
		t.Errorf("Median = %v, want 15", got)
	}
}

func TestMedianIsSymmetric(t *testing.T) {
	// Reversing the data must not change the median.
	s := []float64{1, 2, 3, 4}
	rev := []float64{4, 3, 2, 1}
	if !near(Median(s), Median(rev)) {
		t.Errorf("Median = %v and %v, want the same value", Median(s), Median(rev))
	}
	// A symmetric distribution's median sits at its centre.
	if got := Median([]float64{-10, -1, 1, 10}); !near(got, 0) {
		t.Errorf("Median = %v, want 0", got)
	}
}

func TestMedianDoesNotModifyInput(t *testing.T) {
	in := []float64{4, 1, 3, 2}
	before := append([]float64(nil), in...)
	Median(in)
	if !reflect.DeepEqual(in, before) {
		t.Errorf("input was sorted in place: %v, want %v", in, before)
	}
}

func TestMedianEmptyAndSingle(t *testing.T) {
	if got := Median(nil); got != 0 {
		t.Errorf("Median(nil) = %v, want 0", got)
	}
	if got := Median([]float64{7}); !near(got, 7) {
		t.Errorf("Median = %v, want 7", got)
	}
}

func TestMedianAbsoluteDeviation(t *testing.T) {
	if got := MedianAbsoluteDeviation([]float64{1, 2, 3, 4}); !near(got, 1) {
		t.Errorf("MAD = %v, want 1", got)
	}
	if got := MedianAbsoluteDeviation([]float64{5, 5, 5, 5}); !near(got, 0) {
		t.Errorf("MAD = %v, want 0", got)
	}
}
