package percentileindexbug

import (
	"reflect"
	"testing"
)

func TestPercentileNearestRank(t *testing.T) {
	s := []float64{1, 2, 3, 4}
	cases := []struct{ p, want float64 }{
		{50, 2},
		{25, 1},
		{75, 3},
		{100, 4},
		{0, 1},
		{1, 1},
	}
	for _, c := range cases {
		if got := Percentile(s, c.p); got != c.want {
			t.Errorf("Percentile(%v) = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestPercentileOverAHundredSamples(t *testing.T) {
	s := make([]float64, 100)
	for i := range s {
		s[i] = float64(i + 1) // 1..100
	}
	if got := Percentile(s, 50); got != 50 {
		t.Errorf("p50 = %v, want 50", got)
	}
	if got := Percentile(s, 99); got != 99 {
		t.Errorf("p99 = %v, want 99 — rank 99 of 100, not the maximum", got)
	}
	if got := Percentile(s, 100); got != 100 {
		t.Errorf("p100 = %v, want 100", got)
	}
}

func TestPercentileUnsortedInput(t *testing.T) {
	in := []float64{4, 1, 3, 2}
	before := append([]float64(nil), in...)
	if got := Percentile(in, 50); got != 2 {
		t.Errorf("Percentile = %v, want 2", got)
	}
	if !reflect.DeepEqual(in, before) {
		t.Errorf("input was sorted in place: %v, want %v", in, before)
	}
}

func TestPercentileEdgeCases(t *testing.T) {
	if got := Percentile(nil, 50); got != 0 {
		t.Errorf("Percentile(nil) = %v, want 0", got)
	}
	if got := Percentile([]float64{7}, 50); got != 7 {
		t.Errorf("Percentile = %v, want 7", got)
	}
	if got := Percentile([]float64{1, 2}, 150); got != 2 {
		t.Errorf("Percentile(150) = %v, want 2", got)
	}
}
