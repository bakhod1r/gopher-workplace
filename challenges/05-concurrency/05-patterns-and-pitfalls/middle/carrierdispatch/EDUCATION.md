# Per-Carrier SMS Dispatch

## Intuition

"Ordered" and "concurrent" are not opposites once you pick the right unit. Order is required *within* a carrier and irrelevant *across* carriers, so the carrier is the concurrency unit. Partition on that key and each goroutine's body becomes a plain, boring sequential loop — the easiest correct code you can write.

## Approach

1. Guard the finished context and the empty outbox.
2. Group the outbox into `groups map[string][]Message`, preserving order, and collect the carrier names.
3. Pre-create `receipts[carrier] = make([]string, 0, len(msgs))` for every carrier so the map is never written concurrently.
4. Derive a cancellable context, `defer cancel()`.
5. One goroutine per carrier: loop over its messages, checking `runCtx.Err()` each iteration, calling `send`, and appending to a *local* slice. On error record `firstErr` once and `cancel()`; on success store the local slice into the pre-created map slot under a mutex.
6. `wg.Wait()`, return the error or the map.

## Solution

```go
func DispatchByCarrier(ctx context.Context, outbox []Message, send func(context.Context, Message) (string, error)) (map[string][]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(outbox) == 0 {
		return nil, nil
	}

	groups := make(map[string][]Message)
	var carriers []string
	for _, m := range outbox {
		if _, ok := groups[m.Carrier]; !ok {
			carriers = append(carriers, m.Carrier)
		}
		groups[m.Carrier] = append(groups[m.Carrier], m)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	receipts := make(map[string][]string, len(carriers))

	var mu sync.Mutex
	var firstErr error

	var wg sync.WaitGroup
	for _, carrier := range carriers {
		wg.Add(1)
		go func(carrier string, msgs []Message) {
			defer wg.Done()

			local := make([]string, 0, len(msgs))
			for _, m := range msgs {
				if runCtx.Err() != nil {
					return
				}
				receipt, err := send(runCtx, m)
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
						cancel()
					}
					mu.Unlock()
					return
				}
				local = append(local, receipt)
			}

			mu.Lock()
			receipts[carrier] = local
			mu.Unlock()
		}(carrier, groups[carrier])
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return receipts, nil
}
```

## Walkthrough

Six hundred messages spread over six carriers become six goroutines of one hundred sequential sends. The test's `send` counts how many sends are in flight per carrier and fails if two ever overlap — a design that fanned every message out to a pool would trip that immediately, and would also scramble `m0, m1, m2` order.

Each goroutine builds a `local` slice and publishes it to the shared map in one locked write at the end. That keeps the critical section to a single assignment and means the append-heavy inner loop touches no shared memory at all.

## Pitfalls

- Writing `receipts[carrier] = append(receipts[carrier], r)` from the goroutines without a lock: concurrent map writes, and the runtime aborts.
- One goroutine per *message*: carriers go faster and messages arrive out of order — the bug the partition exists to prevent.
- Building `groups` inside the goroutines: same concurrent-map-write crash, one stage earlier.
- Returning a half-filled map alongside the error: the caller cannot tell which carriers actually received their messages.
