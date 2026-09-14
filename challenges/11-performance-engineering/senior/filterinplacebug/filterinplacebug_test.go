package filterinplacebug

import (
	"reflect"
	"testing"
)

func TestKeepAboveKeepsOnlyTheSurvivors(t *testing.T) {
	got := KeepAbove([]float64{1, 9, 2, 8}, 5)
	want := []float64{9, 8}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("KeepAbove = %v, want %v — the dropped samples are still there", got, want)
	}
}

func TestKeepAboveKeepsEverything(t *testing.T) {
	got := KeepAbove([]float64{6, 7, 8}, 5)
	want := []float64{6, 7, 8}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("KeepAbove = %v, want %v", got, want)
	}
}

func TestKeepAboveKeepsNothing(t *testing.T) {
	if got := KeepAbove([]float64{1, 2}, 5); len(got) != 0 {
		t.Errorf("KeepAbove = %v, want an empty result", got)
	}
}

func TestKeepAboveEmptyInput(t *testing.T) {
	if got := KeepAbove(nil, 5); len(got) != 0 {
		t.Errorf("KeepAbove = %v, want an empty result", got)
	}
}

// TestKeepAboveDoesNotAllocate is the graded constraint: the whole point of
// filtering in place is that it costs nothing.
func TestKeepAboveDoesNotAllocate(t *testing.T) {
	samples := make([]float64, 1024)
	for i := range samples {
		samples[i] = float64(i)
	}

	got := KeepAbove(samples, 512)
	if len(got) != 512 {
		t.Fatalf("KeepAbove kept %d samples, want 512", len(got))
	}
	if cap(got) != cap(samples) {
		t.Errorf("cap(result) = %d, want %d — the filter grew a new array instead "+
			"of reusing the caller's", cap(got), cap(samples))
	}
}
