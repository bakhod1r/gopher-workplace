package copyonwritealiasbug

import (
	"testing"
	"time"
)

func TestSnapshotHoldsCountsAtTimeOfCall(t *testing.T) {
	h := New(2)
	h.Observe(0, 1)
	s := h.Snapshot()
	h.Observe(0, 1)
	if s.Bucket(0) != 1 {
		t.Errorf("snapshot bucket 0 = %d, want 1 — a later write must not reach the snapshot", s.Bucket(0))
	}
	if h.Bucket(0) != 2 {
		t.Errorf("live bucket 0 = %d, want 2", h.Bucket(0))
	}
}

func TestWritingSnapshotLeavesOriginalAlone(t *testing.T) {
	h := New(3)
	h.Observe(2, 5)
	s := h.Snapshot()
	s.Observe(2, 100)
	if h.Bucket(2) != 5 {
		t.Errorf("live bucket 2 = %d, want 5 — writing a snapshot must not mutate the histogram", h.Bucket(2))
	}
}

func TestSnapshotOfEmptyHistogram(t *testing.T) {
	s := New(0).Snapshot()
	if s.Len() != 0 {
		t.Errorf("Len = %d, want 0", s.Len())
	}
}

func TestSnapshotOfSingleBucket(t *testing.T) {
	h := New(1)
	h.Observe(0, 7)
	s := h.Snapshot()
	h.Observe(0, 1)
	if s.Bucket(0) != 7 || h.Bucket(0) != 8 {
		t.Errorf("snapshot = %d, live = %d, want 7 and 8", s.Bucket(0), h.Bucket(0))
	}
}

func TestSnapshotChainStaysIndependentAtScale(t *testing.T) {
	const buckets = 4096
	const rounds = 2000
	type result struct {
		snaps []*Histogram
	}
	done := make(chan result, 1)
	go func() {
		h := New(buckets)
		snaps := make([]*Histogram, 0, rounds)
		for r := 0; r < rounds; r++ {
			h.Observe(r%buckets, 1)
			snaps = append(snaps, h.Snapshot())
		}
		done <- result{snaps: snaps}
	}()
	select {
	case got := <-done:
		for r, s := range got.snaps {
			var sum int64
			for i := 0; i < s.Len(); i++ {
				sum += s.Bucket(i)
			}
			if sum != int64(r+1) {
				t.Fatalf("snapshot %d totals %d, want %d — each snapshot must be frozen at the count it was taken", r, sum, r+1)
			}
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%d snapshots of %d buckets did not finish in 3s", rounds, buckets)
	}
}

func TestSnapshotAllocatesOncePerTable(t *testing.T) {
	h := New(1024)
	if got := testing.AllocsPerRun(20, func() { h.Snapshot() }); got > 4 {
		t.Errorf("AllocsPerRun = %v, want at most 4 — a snapshot is one table copy, not one allocation per bucket", got)
	}
}
