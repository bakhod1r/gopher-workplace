package movingavgwindowbug

import (
	"math"
	"testing"
)

func nearAll(got, want []float64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			return false
		}
	}
	return true
}

func TestWindowOfTwo(t *testing.T) {
	got := Window([]float64{1, 2, 3, 4}, 2)
	want := []float64{1.5, 2.5, 3.5}
	if !nearAll(got, want) {
		t.Errorf("Window = %v, want %v", got, want)
	}
}

func TestWindowOfThree(t *testing.T) {
	got := Window([]float64{1, 2, 3, 4, 5}, 3)
	want := []float64{2, 3, 4}
	if !nearAll(got, want) {
		t.Errorf("Window = %v, want %v", got, want)
	}
}

func TestWindowMatchesDirectComputation(t *testing.T) {
	samples := []float64{5, 1, 9, 3, 7, 2, 8}
	const n = 3
	got := Window(samples, n)
	for i := range got {
		sum := 0.0
		for _, v := range samples[i : i+n] {
			sum += v
		}
		if math.Abs(got[i]-sum/n) > 1e-9 {
			t.Fatalf("window %d = %v, want %v — the running sum has drifted", i, got[i], sum/n)
		}
	}
}

func TestWindowWholeSlice(t *testing.T) {
	got := Window([]float64{1, 2, 3, 4}, 4)
	if !nearAll(got, []float64{2.5}) {
		t.Errorf("Window = %v, want [2.5]", got)
	}
}

func TestWindowGuards(t *testing.T) {
	for _, c := range []struct {
		samples []float64
		n       int
	}{{[]float64{1, 2}, 0}, {[]float64{1, 2}, 3}, {nil, 2}} {
		got := Window(c.samples, c.n)
		if got == nil || len(got) != 0 {
			t.Errorf("Window(%v, %d) = %v, want empty non-nil slice", c.samples, c.n, got)
		}
	}
}
