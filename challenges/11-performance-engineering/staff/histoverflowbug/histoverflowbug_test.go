package histoverflowbug

import (
	"testing"
	"time"
)

func TestTotalBytesEmpty(t *testing.T) {
	if got := New(nil, nil).TotalBytes(); got != 0 {
		t.Errorf("TotalBytes = %d, want 0", got)
	}
}

func TestTotalBytesSingleBucket(t *testing.T) {
	if got := New([]uint32{64}, []uint32{3}).TotalBytes(); got != 192 {
		t.Errorf("TotalBytes = %d, want 192", got)
	}
}

func TestTotalBytesSmallHistogram(t *testing.T) {
	h := New([]uint32{16, 64}, []uint32{2, 1})
	if got := h.TotalBytes(); got != 96 {
		t.Errorf("TotalBytes = %d, want 96", got)
	}
	if got := h.TotalObjects(); got != 3 {
		t.Errorf("TotalObjects = %d, want 3", got)
	}
}

func TestTotalBytesBeyondFourGigabytes(t *testing.T) {
	// 2,000,000 objects of 4096 bytes is about 8 GiB — more than a 32-bit
	// accumulator can hold, and an ordinary size for a captured heap.
	h := New([]uint32{4096}, []uint32{2000000})
	const want = uint64(2000000) * 4096
	if got := h.TotalBytes(); got != want {
		t.Errorf("TotalBytes = %d, want %d — the total must not wrap at 2^32", got, want)
	}
}

func TestTotalBytesAccumulatesAcrossManySmallBuckets(t *testing.T) {
	// No single bucket comes close to 2^32; only the running sum does.
	sizes := make([]uint32, 1000)
	counts := make([]uint32, 1000)
	var want uint64
	for i := range sizes {
		sizes[i] = 1 << 20
		counts[i] = 8
		want += 8 << 20
	}
	if got := New(sizes, counts).TotalBytes(); got != want {
		t.Errorf("TotalBytes = %d, want %d — the running sum overflows long before any bucket does", got, want)
	}
}

func TestTotalBytesScales(t *testing.T) {
	const n = 2000000
	sizes := make([]uint32, n)
	counts := make([]uint32, n)
	var want uint64
	for i := range sizes {
		sizes[i] = 64
		counts[i] = 1000
		want += 64 * 1000
	}
	h := New(sizes, counts)
	done := make(chan uint64, 1)
	go func() { done <- h.TotalBytes() }()
	select {
	case got := <-done:
		if got != want {
			t.Errorf("TotalBytes = %d, want %d", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("TotalBytes did not finish %d buckets in 3s — the sum must be one pass", n)
	}
	if got := testing.AllocsPerRun(5, func() { h.TotalBytes() }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — summing must not allocate per bucket", got)
	}
}
