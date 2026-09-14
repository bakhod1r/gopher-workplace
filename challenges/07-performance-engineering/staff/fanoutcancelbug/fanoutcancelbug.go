// Package fanoutcancelbug — Gopher Workplace challenge.
package fanoutcancelbug

import "sync"

// FindFirst runs pred over items on the given number of workers and returns
// the first item any worker accepts. Once an answer exists the search is
// decided, so the remaining workers must stop pulling work instead of grinding
// through the rest of the input.
//
// Examples:
//
//	FindFirst([]int{1,2,3}, 2, func(v int) bool { return v == 2 }) => 2, true
//	FindFirst([]int{1,2,3}, 2, func(v int) bool { return false }) => 0, false
//	FindFirst(nil, 4, func(v int) bool { return true }) => 0, false
func FindFirst(items []int, workers int, pred func(int) bool) (int, bool) {
	if workers < 1 {
		workers = 1
	}
	in := make(chan int, len(items))
	for _, it := range items {
		in <- it
	}
	close(in)
	found := make(chan int, workers)
	done := make(chan struct{})

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range in {
				// CHANGE CODE BELOW THIS LINE
				select {
				case <-done:
				default:
				}
				// CHANGE CODE ABOVE THIS LINE
				if pred(it) {
					select {
					case found <- it:
					default:
					}
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(found)
	}()

	v, ok := <-found
	close(done)
	for range found {
	}
	return v, ok
}

// Any reports whether any item satisfies pred.
//
// Examples:
//
//	Any([]int{1,2}, 2, func(v int) bool { return v > 1 }) => true
func Any(items []int, workers int, pred func(int) bool) bool {
	_, ok := FindFirst(items, workers, pred)
	return ok
}

// CountMatches scans every item and counts the matches. It is deliberately
// exhaustive: unlike FindFirst, it has no early answer.
//
// Examples:
//
//	CountMatches([]int{1,2,3}, func(v int) bool { return v > 1 }) => 2
func CountMatches(items []int, pred func(int) bool) int {
	n := 0
	for _, it := range items {
		if pred(it) {
			n++
		}
	}
	return n
}
