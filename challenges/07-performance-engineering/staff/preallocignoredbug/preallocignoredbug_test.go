package preallocignoredbug

import "testing"

func TestSumIsUnaffected(t *testing.T) {
	s := []Sample{{"a", 1}, {"b", 2}, {"c", 3}}
	if got := Sum(s, 2); got != 12 {
		t.Errorf("Sum = %v, want 12", got)
	}
}

func TestScaleLength(t *testing.T) {
	s := []Sample{{"a", 1}, {"b", 2}, {"c", 3}}
	if got := len(Scale(s, 2)); got != 3 {
		t.Errorf("len(Scale) = %d, want 3 — the preallocated slots were left in the result", got)
	}
}

func TestScaleValues(t *testing.T) {
	s := []Sample{{"a", 1}, {"b", 2}}
	got := Scale(s, 10)
	if len(got) != 2 || got[0] != 10 || got[1] != 20 {
		t.Errorf("Scale = %v, want [10 20] — the scaled values are not at the front", got)
	}
}

func TestLabelUsesPositions(t *testing.T) {
	s := []Sample{{"a", 1}, {"b", 2}}
	got := Label(s, 10)
	if got["a"] != 10 || got["b"] != 20 {
		t.Errorf("Label = %v, want map[a:10 b:20] — values landed against the wrong names", got)
	}
}

func TestEmptyInput(t *testing.T) {
	if got := Scale(nil, 2); len(got) != 0 {
		t.Errorf("len(Scale(nil)) = %d, want 0", len(got))
	}
}

// Staff dial: at n=100000 the result must be exactly n long and the whole
// scaling must cost a single allocation — the one the prealloc asked for.
func TestScaleAtScaleAllocatesOnce(t *testing.T) {
	const n = 100000
	samples := make([]Sample, n)
	for i := range samples {
		samples[i] = Sample{Name: "s", Value: float64(i)}
	}

	got := Scale(samples, 1)
	if len(got) != n {
		t.Fatalf("len(Scale) = %d, want %d — appends ran past the preallocated space", len(got), n)
	}
	if got[0] != 0 || got[n-1] != float64(n-1) {
		t.Fatalf("Scale[0]=%v Scale[%d]=%v, want 0 and %v", got[0], n-1, got[n-1], float64(n-1))
	}

	avg := testing.AllocsPerRun(5, func() { _ = Scale(samples, 1) })
	if avg > 1 {
		t.Errorf("AllocsPerRun = %v, want 1 — the result had to grow past its prealloc", avg)
	}
}
