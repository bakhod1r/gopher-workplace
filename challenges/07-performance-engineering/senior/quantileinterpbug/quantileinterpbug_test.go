package quantileinterpbug

import (
	"math"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestInterpolatedMidpoint(t *testing.T) {
	if got := Interpolated([]float64{1, 2, 3, 4}, 50); !near(got, 2.5) {
		t.Errorf("Interpolated(50) = %v, want 2.5", got)
	}
}

func TestInterpolatedQuarters(t *testing.T) {
	s := []float64{1, 2, 3, 4}
	if got := Interpolated(s, 25); !near(got, 1.75) {
		t.Errorf("Interpolated(25) = %v, want 1.75", got)
	}
	if got := Interpolated(s, 75); !near(got, 3.25) {
		t.Errorf("Interpolated(75) = %v, want 3.25", got)
	}
}

func TestInterpolatedEndsLandOnRealSamples(t *testing.T) {
	s := []float64{1, 2, 3, 4}
	if got := Interpolated(s, 0); !near(got, 1) {
		t.Errorf("Interpolated(0) = %v, want 1", got)
	}
	if got := Interpolated(s, 100); !near(got, 4) {
		t.Errorf("Interpolated(100) = %v, want 4", got)
	}
}

func TestInterpolatedTenSamples(t *testing.T) {
	s := make([]float64, 10)
	for i := range s {
		s[i] = float64(i) // 0..9
	}
	// Position (10-1) * 0.5 = 4.5, halfway between 4 and 5.
	if got := Interpolated(s, 50); !near(got, 4.5) {
		t.Errorf("Interpolated(50) = %v, want 4.5", got)
	}
	// Position 9 * 0.9 = 8.1, between 8 and 9.
	if got := Interpolated(s, 90); !near(got, 8.1) {
		t.Errorf("Interpolated(90) = %v, want 8.1", got)
	}
}

func TestInterpolatedEdgeCases(t *testing.T) {
	if got := Interpolated(nil, 50); got != 0 {
		t.Errorf("Interpolated(nil) = %v, want 0", got)
	}
	if got := Interpolated([]float64{7}, 50); !near(got, 7) {
		t.Errorf("Interpolated = %v, want 7", got)
	}
}
