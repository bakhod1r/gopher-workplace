package histdynamicbucketbug

import "testing"

func linearBounds(n int) []int64 {
	b := make([]int64, n)
	for i := range b {
		b[i] = int64(i + 1)
	}
	return b
}

func TestBucketEdges(t *testing.T) {
	h := New([]int64{10, 20, 30})
	for _, tc := range []struct {
		v      int64
		bucket int
	}{{-5, 0}, {10, 0}, {11, 1}, {20, 1}, {21, 2}, {30, 2}, {31, 3}, {1 << 40, 3}} {
		h2 := New([]int64{10, 20, 30})
		h2.Observe(tc.v)
		if h2.Count(tc.bucket) != 1 {
			t.Errorf("Observe(%d) did not land in bucket %d", tc.v, tc.bucket)
		}
	}
	if h.Buckets() != 4 {
		t.Errorf("Buckets = %d, want 4", h.Buckets())
	}
}

func TestTotalCountsEverySample(t *testing.T) {
	h := New([]int64{1, 2, 3})
	for i := 0; i < 100; i++ {
		h.Observe(int64(i % 5))
	}
	if h.Total() != 100 {
		t.Errorf("Total = %d, want 100", h.Total())
	}
}

func TestNoBounds(t *testing.T) {
	h := New(nil)
	h.Observe(42)
	if h.Buckets() != 1 || h.Count(0) != 1 {
		t.Errorf("a histogram with no bounds put the sample in %d buckets", h.Buckets())
	}
}

func TestLookupIsLogarithmicOnSpreadSamples(t *testing.T) {
	const buckets, n = 1024, 100000
	h := New(linearBounds(buckets))
	for i := 0; i < n; i++ {
		h.Observe(int64(i % buckets))
	}
	budget := 12 * n
	if h.Comparisons > budget {
		t.Errorf("Comparisons = %d for %d samples over %d buckets, want at most %d — every sample walks the bound list", h.Comparisons, n, buckets, budget)
	}
}

func TestLookupIsLogarithmicOnTailSamples(t *testing.T) {
	const buckets, n = 1024, 100000
	h := New(linearBounds(buckets))
	for i := 0; i < n; i++ {
		h.Observe(int64(buckets - 1))
	}
	if h.Total() != n {
		t.Fatalf("Total = %d, want %d", h.Total(), n)
	}
	budget := 12 * n
	if h.Comparisons > budget {
		t.Errorf("Comparisons = %d for %d samples in the top bucket, want at most %d — slow samples pay for every bound below them", h.Comparisons, n, budget)
	}
}

func TestCountsAreUnchangedByTheLookupStrategy(t *testing.T) {
	h := New([]int64{100, 200, 300})
	for _, v := range []int64{50, 150, 150, 250, 999} {
		h.Observe(v)
	}
	want := []int64{1, 2, 1, 1}
	for i, w := range want {
		if h.Count(i) != w {
			t.Errorf("Count(%d) = %d, want %d", i, h.Count(i), w)
		}
	}
}
