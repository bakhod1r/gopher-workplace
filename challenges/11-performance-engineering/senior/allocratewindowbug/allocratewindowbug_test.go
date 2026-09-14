package allocratewindowbug

import (
	"reflect"
	"testing"
)

func TestRatesUsesTheDelta(t *testing.T) {
	got := Rates([]Reading{{0, 1000}, {1000, 3000}})
	if !reflect.DeepEqual(got, []float64{2000}) {
		t.Errorf("Rates = %v, want [2000] — TotalAlloc is cumulative, the rate is its delta", got)
	}
}

func TestRatesIdleProcessRatesZero(t *testing.T) {
	got := Rates([]Reading{{0, 5000}, {1000, 5000}})
	if !reflect.DeepEqual(got, []float64{0}) {
		t.Errorf("Rates = %v, want [0] — nothing was allocated in that second", got)
	}
}

func TestRatesSeveralWindows(t *testing.T) {
	got := Rates([]Reading{{0, 0}, {500, 100}, {1500, 300}})
	want := []float64{200, 200}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Rates = %v, want %v", got, want)
	}
}

func TestRatesSkipsZeroElapsed(t *testing.T) {
	got := Rates([]Reading{{0, 0}, {0, 500}, {1000, 1500}})
	if !reflect.DeepEqual(got, []float64{1000}) {
		t.Errorf("Rates = %v, want [1000] — the delta is against the immediately preceding reading", got)
	}
}

func TestRatesTooFewReadings(t *testing.T) {
	got := Rates([]Reading{{0, 1}})
	if got == nil || len(got) != 0 {
		t.Errorf("Rates = %v, want empty non-nil slice", got)
	}
}
