package quantilebignbug

import "testing"

func TestSmallRuns(t *testing.T) {
	if got := Index(10, 0.5); got != 4 {
		t.Errorf("Index(10, 0.5) = %d, want 4", got)
	}
	if got := Index(1001, 0.99); got != 990 {
		t.Errorf("Index(1001, 0.99) = %d, want 990", got)
	}
}

func TestEdges(t *testing.T) {
	if got := Index(0, 0.5); got != 0 {
		t.Errorf("Index(0, 0.5) = %d, want 0", got)
	}
	if got := Index(100, 1); got != 99 {
		t.Errorf("Index(100, 1) = %d, want 99", got)
	}
	if got := Index(100, 0); got != 0 {
		t.Errorf("Index(100, 0) = %d, want 0", got)
	}
}

func TestOfSorted(t *testing.T) {
	if got := Of([]float64{1, 2, 3, 4}, 0.5); got != 2 {
		t.Errorf("Of = %v, want 2", got)
	}
	if got := OfUnsorted([]float64{4, 1, 3, 2}, 0.5); got != 2 {
		t.Errorf("OfUnsorted = %v, want 2", got)
	}
}

// Staff dial: the index must be exact on a run of twenty million rows. The
// run is generated, never allocated.
func TestExactAtTwentyMillion(t *testing.T) {
	const n = 20_000_000
	cases := []struct {
		p    float64
		want int
	}{
		{0.5, 9999999},
		{0.9, 17999999},
		{0.99, 19799999},
	}
	for _, c := range cases {
		if got := Index(n, c.p); got != c.want {
			t.Errorf("Index(%d, %v) = %d, want %d — off by %d, the index arithmetic lost precision at this size", n, c.p, got, c.want, got-c.want)
		}
	}
}

func TestGeneratedRunQuantileIsExact(t *testing.T) {
	const n = 20_000_000
	gen := func(i int) float64 { return float64(i) }
	if got := OfGenerated(n, 0.99, gen); got != 19799999 {
		t.Errorf("OfGenerated(%d, 0.99) = %v, want 19799999 — the p99 row was picked one past the true rank", n, got)
	}
	if got := OfGenerated(10, 0.5, gen); got != 4 {
		t.Errorf("OfGenerated(10, 0.5) = %v, want 4", got)
	}
}
