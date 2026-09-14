# Warehouse Stock Reservation

## Intuition

A worker pool is one queue and N identical readers. The only interesting question is how a result finds its way back to the right slot. Send the *index* down the queue and the answer writes itself.

## Approach

1. Return `nil` early for an empty basket; clamp `workers` into `[1, len(skus)]`.
2. Allocate `reserved := make([]int, len(skus))` up front.
3. Start `workers` goroutines that `range` over `jobs chan int` and set `reserved[i]`.
4. Feed every index, `close(jobs)`, then `wg.Wait()`.

## Solution

```go
func ReserveStock(skus []string, workers int, reserve func(sku string) int) []int {
	if len(skus) == 0 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(skus) {
		workers = len(skus)
	}

	reserved := make([]int, len(skus))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				reserved[i] = reserve(skus[i])
			}
		}()
	}

	for i := range skus {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	return reserved
}
```

## Walkthrough

With four SKUs and two workers, `jobs` is unbuffered: the dispatcher blocks until a worker takes an index, so at most two reservations are in flight. Worker A may finish index 3 before worker B finishes index 1 — irrelevant, each wrote its own slot. `close(jobs)` ends both `range` loops, `wg.Wait()` returns, and every slot is published to the caller.

## Pitfalls

- Appending results to a shared slice: that is a real data race *and* it scrambles the order.
- Forgetting `close(jobs)` — the workers block on `range` forever and `wg.Wait()` deadlocks.
- Reading `reserved` before `wg.Wait()`; without that edge the writes are not guaranteed visible.
- Buffering `jobs` with `len(skus)`: harmless for correctness, but it no longer bounds anything if you later use the send as backpressure.
