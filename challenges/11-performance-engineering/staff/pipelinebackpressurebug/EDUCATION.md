# The Stage Starts A Goroutine Per Item And Runs Out Of Memory

## Intuition

Concurrency that is not bounded by the stage is bounded by the input. Starting one goroutine per item hands the memory decision to whoever calls `Run`, which is exactly what the `limit` field was introduced to prevent.

## Approach

1. Guard the spawn with a counting semaphore of capacity `limit`.
2. Acquire before starting the work, release when it finishes.

## Solution

```go
sem := make(chan struct{}, s.limit)
for i, it := range items {
	wg.Add(1)
	sem <- struct{}{}
	go func(i, it int) {
		defer wg.Done()
		defer func() { <-sem }()
		out[i] = s.fn(it)
	}(i, it)
}
```

The send blocks once `limit` items are in flight, which is the backpressure: the loop itself stops advancing until one finishes.

## Walkthrough

Two tests pin the contract from both sides. The peak test feeds 200 items through a limit of 3 and fails if more than three are ever inside `fn`. The concurrency test feeds exactly `limit` items whose `fn` will not return until all `limit` of them have started — so a fix that serialises everything deadlocks its way to a failure rather than passing quietly.

Ordering is free here because each goroutine writes its own `out[i]`; no two goroutines touch the same element, so there is no race and no need to sort results afterwards.

## Pitfalls

- Acquiring the semaphore inside the goroutine, which bounds the work but not the goroutines — a million parked goroutines is still a million stacks.
- A worker pool sized from the input length, which is the same bug with more machinery.
- Forgetting `wg.Add` before the spawn; calling it inside the goroutine races with `Wait`.
