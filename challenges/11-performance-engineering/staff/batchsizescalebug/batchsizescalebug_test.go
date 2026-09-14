package batchsizescalebug

import "testing"

func records(n int) []int64 {
	r := make([]int64, n)
	for i := range r {
		r[i] = int64(i)
	}
	return r
}

func TestBatchSizeFloorsAtMinBatch(t *testing.T) {
	if got := BatchSize(0); got != MinBatch {
		t.Errorf("BatchSize(0) = %d, want %d", got, MinBatch)
	}
	if got := BatchSize(100); got != MinBatch {
		t.Errorf("BatchSize(100) = %d, want %d", got, MinBatch)
	}
}

func TestDrainSmallInput(t *testing.T) {
	w := NewWriter()
	if got := w.Drain(records(32)); got != 2 {
		t.Errorf("Drain(32 records) = %d flushes, want 2", got)
	}
	if got := w.Drain(nil); got != 0 {
		t.Errorf("Drain(nil) = %d flushes, want 0", got)
	}
}

func TestDrainWritesEveryRecord(t *testing.T) {
	const n = 100_000
	rec := records(n)
	var want int64
	for _, v := range rec {
		want += v
	}
	w := NewWriter()
	w.Drain(rec)
	if w.Written() != n {
		t.Errorf("Written = %d, want %d", w.Written(), n)
	}
	if w.Sum() != want {
		t.Errorf("Sum = %d, want %d", w.Sum(), want)
	}
}

func TestBatchSizeGrowsWithTheInput(t *testing.T) {
	small := BatchSize(1_000)
	large := BatchSize(1_000_000)
	if large <= small {
		t.Errorf("BatchSize(1000000) = %d, BatchSize(1000) = %d — the batch does not grow with the input", large, small)
	}
	if want := (1_000_000 + MaxFlushes - 1) / MaxFlushes; large != want {
		t.Errorf("BatchSize(1000000) = %d, want %d", large, want)
	}
}

func TestFlushCountStaysBoundedAtScale(t *testing.T) {
	const n = 100_000
	w := NewWriter()
	got := w.Drain(records(n))
	if got > MaxFlushes {
		t.Errorf("Drain(%d records) = %d flushes, want at most %d — flush count is growing with the input", n, got, MaxFlushes)
	}
}

func TestFlushCountBoundedAcrossSizes(t *testing.T) {
	for _, n := range []int{1, 17, 1_000, 50_000, 250_000} {
		w := NewWriter()
		got := w.Drain(records(n))
		if got > MaxFlushes {
			t.Errorf("Drain(%d records) = %d flushes, want at most %d", n, got, MaxFlushes)
		}
		if w.Written() != n {
			t.Errorf("Drain(%d records) wrote %d", n, w.Written())
		}
	}
}
