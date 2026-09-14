# Shipment Tracker

## Intuition

A pool is a fan-out turned inside out: instead of one goroutine per item, you have one goroutine per unit of the scarce resource, and the items flow past them. The queue is a channel, and the only tricky part is shutdown — workers must learn there is no more work, which is precisely what `close` on a channel means.

## Approach

1. Allocate the result slice and normalise `workers` into `[1, len(ids)]`.
2. Start one producer goroutine that sends every index into `jobs` and closes it with a `defer`.
3. Start `workers` goroutines, each `range`ing over `jobs`.
4. In a worker, look up `ids[i]` and write `statuses[i]` — `"unknown"` on error.
5. `wg.Wait()` and return.

## Solution

```go
// Package shipmenttracker — Gopher Workplace challenge.
package shipmenttracker

import "sync"

func TrackShipments(ids []string, workers int, track func(id string) (string, error)) []string {
	statuses := make([]string, len(ids))
	if len(ids) == 0 {
		return statuses
	}
	if workers <= 0 {
		workers = 1
	}
	if workers > len(ids) {
		workers = len(ids)
	}

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range ids {
			jobs <- i
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				status, err := track(ids[i])
				if err != nil {
					statuses[i] = "unknown"
					continue
				}
				statuses[i] = status
			}
		}()
	}
	wg.Wait()
	return statuses
}
```

## Walkthrough

- `pool_smaller_than_input` pushes 20 shipments through 3 workers; the peak gauge never exceeds 3 and every slot is still filled.
- `unknown_in_the_middle` shows the ordering guarantee: whichever worker happens to pull index 1 writes `"unknown"` into that slot.
- `single_worker_is_sequential` degenerates to a serial loop — with the same code.
- `pool_larger_than_input` clamps the pool so idle workers are never created.
- `no_shipments` returns before the channel exists, which also avoids a producer goroutine that would have nothing to send.

## Pitfalls

- Forgetting `close(jobs)`: every worker blocks in `range` forever and `wg.Wait()` deadlocks — the test times out rather than failing.
- Closing the channel from a worker: another worker is still sending nothing, but the producer panics with "send on closed channel". One owner, one closer.
- Producing from the calling goroutine on an unbuffered channel *before* starting the workers, which blocks on the first send.
- Appending results instead of writing `statuses[i]`, which puts the page in completion order.
