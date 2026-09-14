package fanoutsum

import (
	"sync"
	"testing"
)

func TestSum(t *testing.T) {
	nums := make([]int, 1000)
	want := 0
	for i := range nums {
		nums[i] = i
		want += i
	}
	for _, w := range []int{1, 2, 3, 7, 8, 64, 1000, 5000} {
		if got := Sum(nums, w); got != want {
			t.Errorf("Sum(workers=%d) = %d, want %d", w, got, want)
		}
	}
}

func TestSumEdges(t *testing.T) {
	if got := Sum(nil, 4); got != 0 {
		t.Errorf("Sum(nil) = %d, want 0", got)
	}
	if got := Sum([]int{5}, 8); got != 5 {
		t.Errorf("Sum(one, 8) = %d, want 5", got)
	}
	if got := Sum([]int{1, 2}, 0); got != 3 {
		t.Errorf("Sum(_, 0) = %d, want 3: a bad worker count must not lose data", got)
	}
	if got := Sum([]int{1, 2}, -3); got != 3 {
		t.Errorf("Sum(_, -3) = %d, want 3", got)
	}
}

func TestSumRepeatable(t *testing.T) {
	nums := make([]int, 4096)
	for i := range nums {
		nums[i] = i % 17
	}
	first := Sum(nums, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if got := Sum(nums, 8); got != first {
					t.Errorf("Sum = %d, want %d", got, first)
					return
				}
			}
		}()
	}
	wg.Wait()
}
