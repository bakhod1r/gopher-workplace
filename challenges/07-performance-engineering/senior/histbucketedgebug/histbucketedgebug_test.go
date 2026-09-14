package histbucketedgebug

import (
	"reflect"
	"testing"
)

func TestHistogramHalfOpenBuckets(t *testing.T) {
	// Buckets are [0,10), [10,20), [20,30), overflow at 30 and above.
	got := Histogram([]float64{0, 9.99, 10, 19.99, 20, 29.99, 30, 1000}, 10, 3)
	want := []int64{2, 2, 2, 2}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Histogram = %v, want %v", got, want)
	}
}

func TestHistogramMidBucketValuesStayPut(t *testing.T) {
	// 5, 6 and 9 are all inside [0,10) and must not spill into the next bucket.
	got := Histogram([]float64{5, 6, 9}, 10, 2)
	want := []int64{3, 0, 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Histogram = %v, want %v", got, want)
	}
}

func TestHistogramSimple(t *testing.T) {
	got := Histogram([]float64{0, 5, 15}, 10, 1)
	if !reflect.DeepEqual(got, []int64{2, 1}) {
		t.Errorf("Histogram = %v, want [2 1]", got)
	}
}

func TestHistogramDropsNegative(t *testing.T) {
	got := Histogram([]float64{-1, -0.001, 5}, 10, 2)
	if !reflect.DeepEqual(got, []int64{1, 0, 0}) {
		t.Errorf("Histogram = %v, want [1 0 0]", got)
	}
}

func TestHistogramGuards(t *testing.T) {
	for _, c := range []struct {
		width float64
		n     int
	}{{0, 3}, {-1, 3}, {10, 0}} {
		got := Histogram([]float64{1}, c.width, c.n)
		if got == nil || len(got) != 0 {
			t.Errorf("Histogram(_, %v, %d) = %v, want empty non-nil slice", c.width, c.n, got)
		}
	}
}
