package percentileindexbug

import (
	"reflect"
	"testing"
)

func TestPercentileMedian(t *testing.T) {
	if got := Percentile([]int64{1, 2, 3, 4}, 50); got != 2 {
		t.Errorf("Percentile(50) = %d, want 2", got)
	}
}

func TestPercentileP90(t *testing.T) {
	s := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if got := Percentile(s, 90); got != 9 {
		t.Errorf("Percentile(90) = %d, want 9 — the 9th of 10 ordered samples", got)
	}
}

func TestPercentileMinAndMax(t *testing.T) {
	s := []int64{5, 1, 9}
	if got := Percentile(s, 0); got != 1 {
		t.Errorf("Percentile(0) = %d, want 1", got)
	}
	if got := Percentile(s, 100); got != 9 {
		t.Errorf("Percentile(100) = %d, want 9", got)
	}
}

func TestPercentileSingleSample(t *testing.T) {
	if got := Percentile([]int64{7}, 99); got != 7 {
		t.Errorf("Percentile = %d, want 7", got)
	}
}

func TestPercentileDoesNotSortInput(t *testing.T) {
	in := []int64{3, 1, 2}
	Percentile(in, 50)
	if !reflect.DeepEqual(in, []int64{3, 1, 2}) {
		t.Errorf("input reordered: %v", in)
	}
}

func TestPercentileEmpty(t *testing.T) {
	if got := Percentile(nil, 50); got != 0 {
		t.Errorf("Percentile = %d, want 0", got)
	}
}
