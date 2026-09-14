package sketchprecisionbug

import "testing"

func TestAlphaAndCount(t *testing.T) {
	s := New(0.01)
	if s.Alpha() != 0.01 {
		t.Errorf("Alpha = %v, want 0.01", s.Alpha())
	}
	s.Add(1)
	s.Add(2)
	s.Add(1e-6)
	if s.Count() != 3 {
		t.Errorf("Count = %d, want 3", s.Count())
	}
}

// Passes with the bug present: at the top of the range the buckets happen to
// be narrow enough relative to the values landing in them.
func TestLargeValuesAreWithinTheBound(t *testing.T) {
	s := New(0.01)
	for _, v := range []float64{100, 250, 500, 900} {
		if got := s.RelativeError(v); got > 0.01 {
			t.Errorf("RelativeError(%v) = %v, want at most 0.01", v, got)
		}
	}
}

func TestSmallValuesAreWithinTheBound(t *testing.T) {
	s := New(0.01)
	for _, v := range []float64{0.002, 0.005, 0.01, 0.05} {
		if got := s.RelativeError(v); got > 0.01 {
			t.Errorf("RelativeError(%v) = %v, want at most 0.01 — the bucket holding this value is far too wide for its magnitude", v, got)
		}
	}
}

func TestOutOfRangeValuesPassThrough(t *testing.T) {
	s := New(0.01)
	if got := s.Round(1e-9); got != 1e-9 {
		t.Errorf("Round(1e-9) = %v, want 1e-9", got)
	}
	if got := s.Round(1e9); got != 1e9 {
		t.Errorf("Round(1e9) = %v, want 1e9", got)
	}
}

// Staff dial (accuracy): the relative-error guarantee must hold at every
// magnitude the sketch claims to cover, not just the biggest one.
func TestRelativeErrorHoldsAcrossOrdersOfMagnitude(t *testing.T) {
	s := New(0.01)
	worst, worstAt := 0.0, 0.0
	for v := MinValue * 1.5; v < MaxValue; v *= 1.3 {
		if e := s.RelativeError(v); e > worst {
			worst, worstAt = e, v
		}
	}
	if worst > 0.01 {
		t.Errorf("worst relative error = %v at v = %v, want at most 0.01 — the guarantee only holds where the values are large compared to a bucket's width", worst, worstAt)
	}
}

// Staff dial (scale): relative accuracy over six orders of magnitude needs a
// number of buckets that grows with the log of the range, not with the range.
func TestBucketCountIsLogarithmic(t *testing.T) {
	s := New(0.01)
	if s.Buckets() > 1000 {
		t.Errorf("Buckets = %d, want under 1000 — the bucket widths do not grow with the values, so covering the range takes a bucket per fixed slice of it", s.Buckets())
	}
}
