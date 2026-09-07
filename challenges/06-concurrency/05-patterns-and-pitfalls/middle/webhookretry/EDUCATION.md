# Webhook Fan-Out With Retries

## Intuition

Two dials that people often confuse: *how many endpoints at once* (the semaphore) and *how many tries per endpoint* (the retry budget). Keep them independent by holding the semaphore slot across the entire retry loop — then a subscriber that retries three times still occupies exactly one of the `limit` slots, and the outbound connection count stays predictable.

## Approach

1. Guard the finished context and the empty endpoint list; floor `limit` and `attempts` at 1.
2. Derive a cancellable context and `defer cancel()`.
3. `sem := make(chan struct{}, limit)`; for each endpoint, `wg.Add(1)`, acquire a slot, then launch the goroutine.
4. Inside: release the slot with `defer`, then loop up to `attempts` times — bail out if `runCtx.Err() != nil`, call `deliver`, and on success write `out[i]` and return.
5. If the budget runs out, record `firstErr` under a mutex once and `cancel()`.
6. `wg.Wait()`, return the error if any, otherwise `out`.

## Solution

```go
func DeliverAll(ctx context.Context, endpoints []string, limit, attempts int, deliver func(context.Context, string) error) ([]Delivery, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(endpoints) == 0 {
		return nil, nil
	}
	if limit < 1 {
		limit = 1
	}
	if attempts < 1 {
		attempts = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	out := make([]Delivery, len(endpoints))
	sem := make(chan struct{}, limit)

	var mu sync.Mutex
	var firstErr error

	fail := func(err error) {
		mu.Lock()
		if firstErr == nil {
			firstErr = err
			cancel()
		}
		mu.Unlock()
	}

	var wg sync.WaitGroup
	for i, endpoint := range endpoints {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, endpoint string) {
			defer wg.Done()
			defer func() { <-sem }()

			var lastErr error
			for attempt := 1; attempt <= attempts; attempt++ {
				if err := runCtx.Err(); err != nil {
					return
				}
				lastErr = deliver(runCtx, endpoint)
				if lastErr == nil {
					out[i] = Delivery{Endpoint: endpoint, Attempts: attempt}
					return
				}
			}
			fail(lastErr)
		}(i, endpoint)
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
```

## Walkthrough

`flaky-2` fails once and succeeds on its second call, so its goroutine writes `{flaky-2, 2}` and releases the slot. `dead-b` fails `attempts` times, calls `fail`, and cancels `runCtx`; any endpoint that has not started its next attempt sees `runCtx.Err() != nil` at the top of the loop and returns without touching the network. `wg.Wait()` still runs to completion, so the function never returns while a delivery is in flight.

With 150 healthy endpoints and `limit` 4, the main loop blocks on `sem <- struct{}{}` once four goroutines are live, so peak concurrency is capped at 4 and only four goroutines exist at a time.

## Pitfalls

- Acquiring the semaphore inside the goroutine: all 150 goroutines are created at once. The cap on concurrent *deliveries* holds, but the cap on memory does not.
- Releasing the slot after each attempt instead of after the loop: a retrying endpoint can be overtaken and the effective concurrency exceeds `limit`.
- Returning `runCtx.Err()` instead of the recorded `firstErr`: the caller sees `context.Canceled` and never learns which subscriber is dead.
- Checking the context only before the loop: a cancellation that lands mid-budget still spends every remaining attempt.
