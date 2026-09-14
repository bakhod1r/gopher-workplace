package percentiletiebreakbug

import "testing"

func TestEmptyAndSingle(t *testing.T) {
	if got := Percentile(nil, 50); got != 0 {
		t.Errorf("Percentile(nil, 50) = %d, want 0", got)
	}
	if got := Percentile([]int{5}, 99); got != 5 {
		t.Errorf("Percentile([5], 99) = %d, want 5", got)
	}
}

func TestMaxAndInputUntouched(t *testing.T) {
	vs := []int{4, 1, 3, 2}
	if got := Percentile(vs, 100); got != 4 {
		t.Errorf("Percentile(.., 100) = %d, want 4", got)
	}
	if vs[0] != 4 || vs[1] != 1 {
		t.Errorf("input reordered: %v, want [4 1 3 2]", vs)
	}
}

func TestNearestRankOnSmallInput(t *testing.T) {
	vs := []int{1, 2, 3, 4}
	cases := []struct{ p, want int }{
		{1, 1},
		{25, 1},
		{50, 2},
		{75, 3},
		{100, 4},
	}
	for _, c := range cases {
		if got := Percentile(vs, c.p); got != c.want {
			t.Errorf("Percentile([1 2 3 4], %d) = %d, want %d — rank %d of 4 is the %d element", c.p, got, c.want, RankOf(4, c.p), c.want)
		}
	}
}

func TestPercentileAgreesWithRankOf(t *testing.T) {
	vs := make([]int, 0, 100)
	for i := 1; i <= 100; i++ {
		vs = append(vs, i*10)
	}
	for p := 1; p <= 100; p++ {
		want := RankOf(100, p) * 10
		if got := Percentile(vs, p); got != want {
			t.Errorf("Percentile(1..100 by tens, %d) = %d, want %d — the index is one rank off", p, got, want)
		}
	}
}

func TestSummariseSmall(t *testing.T) {
	got := Summarise([]int{1, 2, 3, 4})
	want := Report{P50: 2, P90: 4, P99: 4, Max: 4}
	if got != want {
		t.Errorf("Summarise = %+v, want %+v", got, want)
	}
}

func TestHeavyDuplicationAtScale(t *testing.T) {
	const n = 100_000
	// 100 distinct values, each repeated 1000 times: every percentile lands
	// in the middle of a run of identical samples.
	vs := make([]int, 0, n)
	for i := 0; i < n; i++ {
		vs = append(vs, i/1000)
	}
	cases := []struct{ p, want int }{
		{1, 0},
		{50, 49},
		{90, 89},
		{99, 98},
		{100, 99},
	}
	for _, c := range cases {
		if got := Percentile(vs, c.p); got != c.want {
			t.Errorf("Percentile(n=%d, p%d) = %d, want %d — with %d duplicates of every value, an off-by-one rank crosses into the next value", n, c.p, got, c.want, 1000)
		}
	}
}
