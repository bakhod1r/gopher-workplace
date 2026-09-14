package quantilebignbug

import "testing"

func evenBuckets(n int, each int64) []Bucket {
	out := make([]Bucket, n)
	for i := range out {
		out[i] = Bucket{Upper: float64(i + 1), Count: each}
	}
	return out
}

func TestQuantileSmallTotals(t *testing.T) {
	bs := evenBuckets(10, 10)
	cases := []struct {
		q    float64
		want float64
	}{
		{0, 1},
		{0.5, 5},
		{0.95, 10},
		{1, 10},
	}
	for _, c := range cases {
		if got := Quantile(bs, c.q); got != c.want {
			t.Errorf("Quantile(q=%v) = %v, want %v", c.q, got, c.want)
		}
	}
}

func TestQuantileEmpty(t *testing.T) {
	if got := Quantile(nil, 0.5); got != 0 {
		t.Errorf("Quantile(nil) = %v, want 0", got)
	}
}

func TestQuantileSingleBucket(t *testing.T) {
	if got := Quantile([]Bucket{{Upper: 7, Count: 3}}, 0.99); got != 7 {
		t.Errorf("Quantile = %v, want 7", got)
	}
}

func TestQuantileAtFleetScaleTotals(t *testing.T) {
	// Ten buckets, each holding 2e16 observations: a fleet-wide merge of weeks
	// of counters. The answer must not depend on how large the total is.
	bs := evenBuckets(10, 20_000_000_000_000_000)
	cases := []struct {
		q    float64
		want float64
	}{
		{0.5, 5},
		{0.9, 9},
		{0.99, 10},
	}
	for _, c := range cases {
		if got := Quantile(bs, c.q); got != c.want {
			t.Errorf("Quantile(q=%v) at total 2e17 = %v, want %v — the rank must stay exact at large totals", c.q, got, c.want)
		}
	}
}

func TestQuantileMatchesScaledTotals(t *testing.T) {
	// The same distribution counted at two scales must give the same quantile.
	small := evenBuckets(8, 1_000)
	large := evenBuckets(8, 100_000_000_000_000_000)
	for _, q := range []float64{0.25, 0.5, 0.75, 0.9} {
		if a, b := Quantile(small, q), Quantile(large, q); a != b {
			t.Errorf("q=%v: small total gives %v, large total gives %v — scaling the counts must not move the quantile", q, a, b)
		}
	}
}

func TestQuantileDoesNotAllocate(t *testing.T) {
	bs := evenBuckets(64, 1024)
	if got := testing.AllocsPerRun(100, func() { Quantile(bs, 0.99) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — the query is arithmetic over the buckets", got)
	}
}
