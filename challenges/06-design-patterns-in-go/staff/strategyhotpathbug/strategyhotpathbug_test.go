package strategyhotpathbug

import "testing"

var sink int

func TestTotalWeight(t *testing.T) {
	if got := Total([]int{1, 2, 3}, Weight{Factor: 2}); got != 12 {
		t.Errorf("Total = %d, want 12", got)
	}
}

func TestTotalClamp(t *testing.T) {
	if got := Total([]int{1, 9, 5}, Clamp{Max: 4}); got != 9 {
		t.Errorf("Total = %d, want 9", got)
	}
}

func TestTotalEmpty(t *testing.T) {
	if got := Total(nil, Weight{Factor: 2}); got != 0 {
		t.Errorf("Total = %d, want 0", got)
	}
}

func TestTotalNilStrategy(t *testing.T) {
	if got := Total([]int{1, 2}, nil); got != 0 {
		t.Errorf("Total = %d, want 0", got)
	}
}

func TestTotalLargeBatch(t *testing.T) {
	values := make([]int, 1000)
	want := 0
	for i := range values {
		values[i] = 1000 + i
		want += (1000 + i) * 3
	}
	if got := Total(values, Weight{Factor: 3}); got != want {
		t.Errorf("Total = %d, want %d", got, want)
	}
}

// TestTotalAllocationsAreFlat is the graded test: Total is on the ingest path, so
// its allocation count must not grow with the batch size.
func TestTotalAllocationsAreFlat(t *testing.T) {
	for _, n := range []int{1024, 8192} {
		values := make([]int, n)
		for i := range values {
			values[i] = 1000 + i
		}
		s := Weight{Factor: 2}

		got := testing.AllocsPerRun(20, func() { sink = Total(values, s) })
		if got > 1 {
			t.Errorf("%d values: allocs = %.0f per call, want at most 1: scoring must not allocate per event", n, got)
		}
	}
}

func BenchmarkTotal(b *testing.B) {
	values := make([]int, 8192)
	for i := range values {
		values[i] = 1000 + i
	}
	s := Weight{Factor: 2}
	b.ReportAllocs()
	for b.Loop() {
		sink = Total(values, s)
	}
}
