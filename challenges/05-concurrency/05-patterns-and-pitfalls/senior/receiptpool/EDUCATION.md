# Receipt Render Pool

## Intuition

`return` inside a `for range results` loop looks harmless: the caller gets the error and the batch is over. But the pool does not know that. Four workers are still holding outcomes and blocking on `results <- …`; the feeder is still trying to hand out job 3. They stay parked for the lifetime of the process, holding their stacks and the whole `orders` slice.

Cancelling the context does not save them: a worker parked on `results <- …` is not watching the context, it is waiting for a receiver. The only thing that frees it is somebody reading the channel.

## Approach

1. Do not return from inside the collector loop. Record the first error in a local variable and `cancel()` at that moment.
2. Keep ranging `results`, so the workers that are already blocked on their send get through and finish.
3. When the loop ends, `results` has been closed by the closer goroutine — which only happens after `wg.Wait()`, i.e. after every worker has returned.
4. Return `nil, firstErr` if a failure was recorded, otherwise the ordered receipts.

## Solution

```go
// Package receiptpool — Gopher Workplace challenge.
package receiptpool

import (
	"context"
	"sync"
)

// RenderReceipts renders every order's receipt on a pool of workers and returns
// them in order. The pool shares one cancellable context so that the first
// render failure stops the remaining work.
//
// Examples:
//
//	RenderReceipts(live ctx, ["a" "b"], 2, render)     => ["pdf:a" "pdf:b"]
//	RenderReceipts(live ctx, ["a" "bad-b"], 2, render) => errRender
//	RenderReceipts(live ctx, nil, 2, render)           => nil
func RenderReceipts(ctx context.Context, orders []string, workers int, render func(context.Context, string) (string, error)) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return nil, nil
	}
	if workers < 1 {
		workers = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	type outcome struct {
		seq     int
		receipt string
		err     error
	}

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range orders {
			select {
			case jobs <- i:
			case <-runCtx.Done():
				return
			}
		}
	}()

	results := make(chan outcome)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				receipt, err := render(runCtx, orders[i])
				results <- outcome{seq: i, receipt: receipt, err: err}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]string, len(orders))
	var firstErr error
	for r := range results {
		if r.err != nil {
			if firstErr == nil {
				firstErr = r.err
				cancel()
			}
			continue
		}
		out[r.seq] = r.receipt
	}

	if firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}
```

## Walkthrough

- `template_failure` passes either way — the caller sees `errRender` in both versions. That is what makes this defect dangerous in review: the unit test of the *behaviour* is green.
- `TestRenderReceiptsLeavesNoWorkersBehind` renders 400 orders with the failure at index 1. In the broken version the collector returns after the second outcome, leaving four workers and the feeder blocked; the goroutine count never comes back down and the bounded check fails after three seconds instead of hanging.
- With the fix, `cancel()` stops the feeder handing out new jobs and the drain lets every in-flight worker complete its send, so `wg.Wait()` completes, `results` closes, and the loop ends with the goroutine count back at its baseline.

## Pitfalls

- Calling `cancel()` and returning immediately: a worker blocked on an unbuffered send never looks at the context. Cancel *and* drain.
- Buffering `results` to `len(orders)` so the sends never block: it hides the leak by making it a memory cost instead, and the feeder still stalls on a large batch.
- Recording every error instead of the first: harmless here, but the caller then gets whichever failure the scheduler surfaced last.
- Moving the `cancel()` into the closer goroutine: it runs after `wg.Wait()`, which is exactly the moment nobody needs it any more.
