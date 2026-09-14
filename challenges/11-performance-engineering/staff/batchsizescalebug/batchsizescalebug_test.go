package batchsizescalebug

import (
	"testing"
	"time"
)

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSplitFillsEachBatchToTheLimit(t *testing.T) {
	got := Split(10, 4)
	want := []int{4, 4, 2}
	if !equal(got, want) {
		t.Errorf("Split(10, 4) = %v, want %v", got, want)
	}
}

func TestSplitExactMultiple(t *testing.T) {
	got := Split(8, 4)
	want := []int{4, 4}
	if !equal(got, want) {
		t.Errorf("Split(8, 4) = %v, want %v", got, want)
	}
}

func TestSplitSingleSample(t *testing.T) {
	got := Split(1, 4)
	want := []int{1}
	if !equal(got, want) {
		t.Errorf("Split(1, 4) = %v, want %v", got, want)
	}
}

func TestSplitNothingToFlush(t *testing.T) {
	if got := Split(0, 4); got != nil {
		t.Errorf("Split(0, 4) = %v, want nil", got)
	}
}

func TestSplitLimitOfOne(t *testing.T) {
	got := Split(3, 1)
	want := []int{1, 1, 1}
	if !equal(got, want) {
		t.Errorf("Split(3, 1) = %v, want %v", got, want)
	}
}

func TestSplitScalesWithTheLimitNotWithN(t *testing.T) {
	const n = 4000000
	const limit = 1000
	done := make(chan []int, 1)
	go func() { done <- Split(n, limit) }()
	select {
	case got := <-done:
		if len(got) != n/limit {
			t.Fatalf("Split(%d, %d) planned %d batches, want %d — the batch count must fall as the limit rises", n, limit, len(got), n/limit)
		}
		sum := 0
		for _, s := range got {
			if s > limit {
				t.Fatalf("batch of %d exceeds the limit %d", s, limit)
			}
			sum += s
		}
		if sum != n {
			t.Fatalf("batches sum to %d, want %d", sum, n)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Split did not plan %d samples in 3s", n)
	}
}
