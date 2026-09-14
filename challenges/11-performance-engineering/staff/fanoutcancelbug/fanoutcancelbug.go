// Package fanoutcancelbug — Gopher Workplace challenge.
package fanoutcancelbug

import (
	"context"
	"sync"
)

// FanOut applies f to every item across workers goroutines and returns the
// results in input order.
//
// The whole queue is handed to the workers before they start, so cancellation
// is the workers' job: once ctx is done, a worker must stop taking work and
// exit. FanOut then returns ctx.Err() and a nil slice. Every goroutine it
// started has exited by the time it returns.
//
// Examples:
//
//	FanOut(ctx, []int{1, 2}, 2, double) => []int{2, 4}, nil
//	FanOut(cancelled, items, 4, f)      => nil, context.Canceled
func FanOut(ctx context.Context, items []int, workers int, f func(int) int) ([]int, error) {
	out := make([]int, len(items))
	jobs := make(chan int, len(items))
	for i := range items {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				// CHANGE CODE BELOW THIS LINE
				out[i] = f(items[i])
				// CHANGE CODE ABOVE THIS LINE
			}
		}()
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
