package histmergewidthbug

import (
	"reflect"
	"testing"
)

func TestMergeMatchingBounds(t *testing.T) {
	a := Hist{[]float64{1, 5}, []int64{1, 2, 3}}
	b := Hist{[]float64{1, 5}, []int64{10, 20, 30}}
	got, ok := Merge(a, b)
	if !ok {
		t.Fatal("Merge reported failure for matching bounds")
	}
	want := Hist{[]float64{1, 5}, []int64{11, 22, 33}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Merge = %v, want %v", got, want)
	}
}

func TestMergeRejectsDifferentEdges(t *testing.T) {
	a := Hist{[]float64{1, 5}, []int64{1, 1, 1}}
	b := Hist{[]float64{1, 6}, []int64{1, 1, 1}}
	if _, ok := Merge(a, b); ok {
		t.Error("Merge accepted histograms with the same number of bounds but different edges")
	}
}

func TestMergeRejectsCompletelyDifferentScales(t *testing.T) {
	// Milliseconds against microseconds: same shape, incomparable counts.
	ms := Hist{[]float64{1, 10, 100}, []int64{5, 5, 5, 5}}
	us := Hist{[]float64{1000, 10000, 100000}, []int64{5, 5, 5, 5}}
	if _, ok := Merge(ms, us); ok {
		t.Error("Merge accepted histograms on different scales")
	}
}

func TestMergeRejectsMismatchedLengths(t *testing.T) {
	a := Hist{[]float64{1, 5}, []int64{1, 1, 1}}
	c := Hist{[]float64{1}, []int64{1, 1}}
	if _, ok := Merge(a, c); ok {
		t.Error("Merge accepted a different number of bounds")
	}
}

func TestMergeRejectsMalformed(t *testing.T) {
	good := Hist{[]float64{1}, []int64{1, 1}}
	bad := Hist{[]float64{1}, []int64{1}}
	if _, ok := Merge(good, bad); ok {
		t.Error("Merge accepted a malformed histogram")
	}
}

func TestMergeDoesNotAliasInputs(t *testing.T) {
	a := Hist{[]float64{1, 5}, []int64{1, 2, 3}}
	b := Hist{[]float64{1, 5}, []int64{10, 20, 30}}
	got, _ := Merge(a, b)
	got.Counts[0] = 999
	got.Bounds[0] = 999
	if a.Counts[0] != 1 || a.Bounds[0] != 1 || b.Counts[0] != 10 {
		t.Errorf("an input was aliased: a = %v, b = %v", a, b)
	}
}
