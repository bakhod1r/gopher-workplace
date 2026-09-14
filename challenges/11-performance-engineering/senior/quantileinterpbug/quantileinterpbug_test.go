package quantileinterpbug

import (
	"reflect"
	"testing"
)

func TestQuantileMedianBetweenTwo(t *testing.T) {
	if got := Quantile([]float64{1, 2, 3, 4}, 0.5); got != 2.5 {
		t.Errorf("Quantile(0.5) = %v, want 2.5", got)
	}
}

func TestQuantileLeansTowardTheNearerSample(t *testing.T) {
	got := Quantile([]float64{0, 10}, 0.25)
	if got != 2.5 {
		t.Errorf("Quantile(0.25) = %v, want 2.5 — a quarter of the way up, not three quarters", got)
	}
}

func TestQuantileExactRank(t *testing.T) {
	if got := Quantile([]float64{1, 2, 3}, 0.5); got != 2 {
		t.Errorf("Quantile(0.5) = %v, want 2", got)
	}
}

func TestQuantileEnds(t *testing.T) {
	s := []float64{4, 1, 9}
	if got := Quantile(s, 0); got != 1 {
		t.Errorf("Quantile(0) = %v, want 1", got)
	}
	if got := Quantile(s, 1); got != 9 {
		t.Errorf("Quantile(1) = %v, want 9", got)
	}
}

func TestQuantileDoesNotReorderInput(t *testing.T) {
	in := []float64{3, 1, 2}
	Quantile(in, 0.5)
	if !reflect.DeepEqual(in, []float64{3, 1, 2}) {
		t.Errorf("input reordered: %v", in)
	}
}

func TestQuantileEmpty(t *testing.T) {
	if got := Quantile(nil, 0.5); got != 0 {
		t.Errorf("Quantile = %v, want 0", got)
	}
}
