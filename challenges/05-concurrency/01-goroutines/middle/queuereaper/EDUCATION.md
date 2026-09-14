# Queue Reaper

## Intuition

Spawning a goroutine is cheap; the resource behind it is not. The semaphore separates the two: every queue still gets its own goroutine immediately, but only `maxParallel` of them are inside the `purge` call at any instant. The buffered channel is the whole mechanism — a send takes a slot, a receive gives it back.

## Approach

1. Create `slots := make(chan struct{}, maxParallel)` only when `maxParallel > 0`; otherwise leave it nil.
2. One goroutine per queue, `defer wg.Done()` first.
3. If `slots != nil`, send into it to acquire and `defer func(){ <-slots }()` to release.
4. Call `purge`; on error append the name under the mutex, otherwise add the count to the atomic total.
5. `wg.Wait()`, sort the failures, normalise nil, return.

## Solution

```go
// Package queuereaper — Gopher Workplace challenge.
package queuereaper

import (
	"sort"
	"sync"
	"sync/atomic"
)

func PurgeQueues(queues []string, maxParallel int, purge func(queue string) (int, error)) (int, []string) {
	var (
		reaped atomic.Int64
		mu     sync.Mutex
		failed []string
		wg     sync.WaitGroup
	)

	var slots chan struct{}
	if maxParallel > 0 {
		slots = make(chan struct{}, maxParallel)
	}

	for _, queue := range queues {
		wg.Add(1)
		go func(queue string) {
			defer wg.Done()
			if slots != nil {
				slots <- struct{}{}
				defer func() { <-slots }()
			}
			n, err := purge(queue)
			if err != nil {
				mu.Lock()
				failed = append(failed, queue)
				mu.Unlock()
				return
			}
			reaped.Add(int64(n))
		}(queue)
	}
	wg.Wait()

	sort.Strings(failed)
	if failed == nil {
		failed = []string{}
	}
	return int(reaped.Load()), failed
}
```

## Walkthrough

- `limit_one_is_sequential` puts six goroutines behind a one-slot semaphore; the peak gauge in the test can never exceed 1.
- `limit_below_input` runs nine queues three at a time — spawned all at once, admitted in threes.
- `unlimited` leaves `slots` nil, so the branch is skipped entirely and no peak assertion applies.
- `one_locked` releases its slot through the `defer` even though it returns early on the error path — the `live` counter is back to zero at the end.
- `no_queues` allocates a semaphore nobody uses and returns the zero values.

## Pitfalls

- Acquiring the slot before the `go` statement: the loop then blocks, and the goroutines are no longer spawned up front.
- Releasing with a plain `<-slots` at the end of the body, which is skipped by the early `return` on error — the pool drains to zero free slots and the run deadlocks.
- Using an unbuffered channel, which caps concurrency at one no matter what the caller asked for.
- Sending on a nil channel in the unlimited case, which blocks forever.
