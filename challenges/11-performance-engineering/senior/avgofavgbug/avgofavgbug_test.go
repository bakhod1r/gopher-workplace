package avgofavgbug

import "testing"

func TestAvgWeightsByOperationCount(t *testing.T) {
	got := AvgNsPerOp([]Batch{{1, 100}, {99, 99}})
	want := 199.0 / 100.0
	if got != want {
		t.Errorf("AvgNsPerOp = %v, want %v — one slow operation must not outweigh 99 fast ones", got, want)
	}
}

func TestAvgEqualBatches(t *testing.T) {
	got := AvgNsPerOp([]Batch{{10, 100}, {10, 200}})
	if got != 15 {
		t.Errorf("AvgNsPerOp = %v, want 15", got)
	}
}

func TestAvgSingleBatch(t *testing.T) {
	if got := AvgNsPerOp([]Batch{{4, 10}}); got != 2.5 {
		t.Errorf("AvgNsPerOp = %v, want 2.5", got)
	}
}

func TestAvgSkipsEmptyBatches(t *testing.T) {
	got := AvgNsPerOp([]Batch{{0, 500}, {2, 10}})
	if got != 5 {
		t.Errorf("AvgNsPerOp = %v, want 5 — a batch that ran nothing contributes nothing", got)
	}
}

func TestAvgNoOps(t *testing.T) {
	if got := AvgNsPerOp([]Batch{{0, 5}}); got != 0 {
		t.Errorf("AvgNsPerOp = %v, want 0", got)
	}
}
