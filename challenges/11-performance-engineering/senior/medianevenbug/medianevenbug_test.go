package medianevenbug

import (
	"reflect"
	"testing"
)

func TestMedianEvenCount(t *testing.T) {
	if got := Median([]float64{1, 2, 3, 4}); got != 2.5 {
		t.Errorf("Median = %v, want 2.5 — the mean of the two middle samples", got)
	}
}

func TestMedianOddCount(t *testing.T) {
	if got := Median([]float64{5, 1, 3}); got != 3 {
		t.Errorf("Median = %v, want 3", got)
	}
}

func TestMedianTwoSamples(t *testing.T) {
	if got := Median([]float64{10, 20}); got != 15 {
		t.Errorf("Median = %v, want 15", got)
	}
}

func TestMedianDoesNotSortInput(t *testing.T) {
	in := []float64{3, 1, 2}
	Median(in)
	if !reflect.DeepEqual(in, []float64{3, 1, 2}) {
		t.Errorf("input reordered: %v", in)
	}
}

func TestMedianEmpty(t *testing.T) {
	if got := Median(nil); got != 0 {
		t.Errorf("Median = %v, want 0", got)
	}
}
