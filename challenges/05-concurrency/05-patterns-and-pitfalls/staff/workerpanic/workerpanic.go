// Package workerpanic — Gopher Workplace challenge.
package workerpanic

import (
	"fmt"
	"sync"
)

// Result is what one task produced: a value, or the failure that ended it.
type Result struct {
	Task int
	Val  int
	Err  error
}

// Run processes every task through workers goroutines and returns one result per
// task, in task order.
//
// Tasks are customer-supplied templates rendered by third-party code. One of
// them panicking is an ordinary Tuesday — a nil map, a bad index — and it must
// fail that task only. A panic in a worker goroutine that nobody recovers takes
// the whole process down, and with it every other customer's batch.
//
// Examples:
//
//	one task panics  => that task reports an error, the rest still succeed
func Run(workers int, tasks []int, do func(task int) int) []Result {
	out := make([]Result, len(tasks))

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range tasks {
			jobs <- i
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				// CHANGE CODE BELOW THIS LINE
				out[i] = Result{Task: tasks[i], Val: do(tasks[i])}
				// CHANGE CODE ABOVE THIS LINE
			}
		}()
	}
	wg.Wait()

	return out
}

// errFromPanic turns a recovered value into an error.
func errFromPanic(r any) error {
	if err, ok := r.(error); ok {
		return fmt.Errorf("task panicked: %w", err)
	}
	return fmt.Errorf("task panicked: %v", r)
}
