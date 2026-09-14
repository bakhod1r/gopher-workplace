# At Most n Goroutines At Once

## Intuition

A buffered channel is already a counting semaphore: capacity is the permit count, a send is an acquire, a receive is a release. Acquiring before the `go` statement is what keeps the goroutine count bounded rather than just the running-task count.

## Approach

1. Clamp `limit` to at least 1 and make a channel with that capacity.
2. For each non-nil task, send into the semaphore, then `wg.Add(1)` and launch.
3. In the goroutine, defer both `wg.Done()` and the receive from the semaphore.
4. `wg.Wait()` before returning.

## Solution

```go
import "sync"

// Run executes every task, with at most limit of them running
// concurrently.
//
// It returns only after all tasks have finished. A limit below 1 is treated
// as 1; a nil task is skipped.
//
// Examples:
//
// 	Run(tasks, 4) runs all tasks, never more than 4 at a time
func Run(tasks []func(), limit int)  {
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, task := range tasks {
		if task == nil {
			continue
		}
		sem <- struct{}{}
		wg.Add(1)
		go func(task func()) {
			defer wg.Done()
			defer func() { <-sem }()
			task()
		}(task)
	}
	wg.Wait()
}
```

## Walkthrough

Releasing with a deferred receive means a task that panics still gives its slot back — without it, one panic would wedge the remaining tasks forever.

## Pitfalls

- Acquiring inside the goroutine, which bounds concurrent work but still spawns every goroutine at once.
- Releasing the slot on the normal path only, so a panicking task deadlocks the rest.
- Calling `wg.Add` inside the goroutine, which races with `Wait` and can return before anything ran.
