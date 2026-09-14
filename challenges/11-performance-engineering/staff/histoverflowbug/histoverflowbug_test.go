package histoverflowbug

import "testing"

func TestSmallVolume(t *testing.T) {
	h := New([]int64{10, 100})
	for i := 0; i < 1000; i++ {
		h.Observe(5)
	}
	if h.Count(0) != 1000 {
		t.Errorf("Count(0) = %d, want 1000", h.Count(0))
	}
	if h.Total() != 1000 {
		t.Errorf("Total = %d, want 1000", h.Total())
	}
}

func TestBucketPlacement(t *testing.T) {
	h := New([]int64{10, 100})
	h.Observe(10)
	h.Observe(11)
	h.Observe(101)
	if h.Count(0) != 1 || h.Count(1) != 1 || h.Count(2) != 1 {
		t.Errorf("counts = [%d %d %d], want [1 1 1]", h.Count(0), h.Count(1), h.Count(2))
	}
}

func TestEmptyHistogram(t *testing.T) {
	h := New(nil)
	if h.Buckets() != 1 || h.Total() != 0 {
		t.Errorf("fresh histogram: Buckets = %d, Total = %d, want 1 and 0", h.Buckets(), h.Total())
	}
}

func TestProductionVolumeInOneBucket(t *testing.T) {
	const n = 200000
	h := New([]int64{10, 100})
	for i := 0; i < n; i++ {
		h.Observe(5)
	}
	if got := h.Count(0); got != n {
		t.Errorf("Count(0) = %d after %d samples, want %d — the bucket tally wrapped around", got, n, n)
	}
	if got := h.Total(); got != n {
		t.Errorf("Total = %d after %d samples, want %d", got, n, n)
	}
}

func TestTotalIsMonotonic(t *testing.T) {
	h := New([]int64{10})
	var prev uint64
	for i := 0; i < 100000; i++ {
		h.Observe(1)
		got := h.Total()
		if got < prev {
			t.Fatalf("Total went backwards at sample %d: %d after %d — the tally overflowed its type", i, got, prev)
		}
		prev = got
	}
	if prev != 100000 {
		t.Errorf("Total = %d, want 100000", prev)
	}
}

func TestMergeAccumulatesAcrossPods(t *testing.T) {
	const perPod, pods = 50000, 8
	dst := New([]int64{10})
	for p := 0; p < pods; p++ {
		src := New([]int64{10})
		for i := 0; i < perPod; i++ {
			src.Observe(1)
		}
		dst.Merge(src)
	}
	want := uint64(perPod * pods)
	if got := dst.Total(); got != want {
		t.Errorf("Total after merging %d pods = %d, want %d — the merged tallies did not fit", pods, got, want)
	}
}
