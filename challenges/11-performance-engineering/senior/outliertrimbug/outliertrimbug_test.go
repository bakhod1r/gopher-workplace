package outliertrimbug

import (
	"reflect"
	"testing"
)

func TestTrimBothEndsEqually(t *testing.T) {
	got := Trim([]int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 10)
	want := []int64{2, 3, 4, 5, 6, 7, 8, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Trim = %v, want %v — one sample off each end, not two off the top", got, want)
	}
}

func TestTrimZeroPercentKeepsEverything(t *testing.T) {
	got := Trim([]int64{3, 1, 2}, 0)
	want := []int64{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Trim = %v, want %v", got, want)
	}
}

func TestTrimBelowOneSamplePerEnd(t *testing.T) {
	got := Trim([]int64{1, 2, 3, 4}, 10)
	want := []int64{1, 2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Trim = %v, want %v — 4*10/100 floors to 0, so nothing is trimmed", got, want)
	}
}

func TestTrimDoesNotReorderInput(t *testing.T) {
	in := []int64{3, 1, 2}
	Trim(in, 0)
	if !reflect.DeepEqual(in, []int64{3, 1, 2}) {
		t.Errorf("input reordered: %v", in)
	}
}

func TestTrimEmpty(t *testing.T) {
	got := Trim(nil, 10)
	if got == nil || len(got) != 0 {
		t.Errorf("Trim = %v, want empty non-nil slice", got)
	}
}
