package batchflushlostbug

import (
	"reflect"
	"testing"
)

func TestExactMultiple(t *testing.T) {
	if got := BatchSizes(4, 2); !reflect.DeepEqual(got, []int{2, 2}) {
		t.Errorf("BatchSizes(4, 2) = %v, want [2 2]", got)
	}
}

func TestRemainderIsFlushed(t *testing.T) {
	if got := BatchSizes(5, 2); !reflect.DeepEqual(got, []int{2, 2, 1}) {
		t.Errorf("BatchSizes(5, 2) = %v, want [2 2 1] — the trailing partial batch was dropped", got)
	}
}

func TestFewerItemsThanOneBatch(t *testing.T) {
	if got := BatchSizes(1, 4); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("BatchSizes(1, 4) = %v, want [1]", got)
	}
}

func TestNoItemsFlushesNothing(t *testing.T) {
	if got := BatchSizes(0, 4); len(got) != 0 {
		t.Errorf("BatchSizes(0, 4) = %v, want no batches", got)
	}
}

func TestSumBatchedLosesNothing(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7}
	if got := SumBatched(items, 3); got != 28 {
		t.Errorf("SumBatched = %d, want 28", got)
	}
}

func TestNonPositiveSize(t *testing.T) {
	called := false
	FlushEvery([]int{1, 2}, 0, func([]int) { called = true })
	if called {
		t.Error("flush was called with size 0, want no call")
	}
}
