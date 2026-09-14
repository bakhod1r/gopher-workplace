# Partial Sums, One Merge

## Intuition

Addition is associative, so the order of the partial sums does not matter. That is what lets each worker finish alone and the merge be a single pass at the end.

## Approach

1. Clamp `workers` to at least 1 and at most `len(nums)`; return 0 for an empty slice.
2. Allocate `partial` with one slot per worker and compute `chunk` with a ceiling divide.
3. Launch each worker over `nums[lo:hi]`, writing only `partial[w]`.
4. `wg.Wait()`, then sum `partial`.

## Solution

```go
import "sync"

// Sum adds nums using the given number of goroutines.
//
// Each worker accumulates into storage only it touches and the totals are
// combined once at the end, so no shared counter is contended.
//
// Examples:
//
// 	Sum([]int{1, 2, 3}, 2) => 6
func Sum(nums []int, workers int) int {
	if workers < 1 {
		workers = 1
	}
	if len(nums) == 0 {
		return 0
	}
	if workers > len(nums) {
		workers = len(nums)
	}
	partial := make([]int, workers)
	chunk := (len(nums) + workers - 1) / workers
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		lo := w * chunk
		if lo >= len(nums) {
			break
		}
		hi := lo + chunk
		if hi > len(nums) {
			hi = len(nums)
		}
		wg.Add(1)
		go func(w, lo, hi int) {
			defer wg.Done()
			s := 0
			for _, v := range nums[lo:hi] {
				s += v
			}
			partial[w] = s
		}(w, lo, hi)
	}
	wg.Wait()
	total := 0
	for _, s := range partial {
		total += s
	}
	return total
}
```

## Walkthrough

Passing `w`, `lo`, and `hi` as arguments — or capturing per-iteration variables — is what keeps each goroutine on its own range; a shared loop variable would have every worker fight over the same slot.

## Pitfalls

- Incrementing one shared total under a mutex, which serialises the whole computation.
- Using `len(nums)/workers`, which drops the remainder when the split is uneven.
- Not clamping `workers` above `len(nums)`, which produces empty chunks with negative or out-of-range bounds.
