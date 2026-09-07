# Payment Settlement Batch

## Intuition

Every piece of the error path exists — the mutex, the `firstErr` variable, the `cancel` function, and the epilogue that returns `nil, err`. The only thing missing is the line that connects the worker's failure to that machinery. `continue` looks like an ordinary loop skip; here it is a data-loss decision.

The result is the worst kind of batch job: the operator sees a green run, the receipt list quietly holds an empty string where a settlement should be, and nobody retries the payment.

## Approach

1. In the worker, when `settle` returns an error, take `mu`.
2. If `firstErr` is still nil, store the error and call `cancel()` — once, so the reported failure is the first one, not the last.
3. Unlock and `continue`; the epilogue already turns a non-nil `firstErr` into `nil, err`.
4. On success, keep writing `out[i]`; each index has exactly one writer, so it needs no lock.

## Solution

```go
// Package settleerror — Gopher Workplace challenge.
package settleerror

import (
	"context"
	"sync"
)

// SettleBatch settles every payment in the batch on a pool of workers and
// returns the settlement receipts in batch order.
//
// Settlement is all-or-nothing for the caller: if any payment fails, the batch
// must report that failure so the operator can retry it, rather than handing
// back a receipt list with holes in it.
//
// Examples:
//
//	SettleBatch(live ctx, ["a" "b"], 2, settle)     => ["stl:a" "stl:b"]
//	SettleBatch(live ctx, ["a" "bad-b"], 2, settle) => errSettle
//	SettleBatch(live ctx, nil, 2, settle)           => nil
func SettleBatch(ctx context.Context, payments []string, workers int, settle func(context.Context, string) (string, error)) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(payments) == 0 {
		return nil, nil
	}
	if workers < 1 {
		workers = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	out := make([]string, len(payments))

	var mu sync.Mutex
	var firstErr error

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range payments {
			select {
			case jobs <- i:
			case <-runCtx.Done():
				return
			}
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if runCtx.Err() != nil {
					continue
				}
				receipt, err := settle(runCtx, payments[i])
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
						cancel()
					}
					mu.Unlock()
					continue
				}
				out[i] = receipt
			}
		}()
	}
	wg.Wait()

	mu.Lock()
	err := firstErr
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
```

## Walkthrough

- `one_declined` and `all_declined` fail loudly in the broken version: it returns `["stl:a", "", "stl:c"], nil` — receipts with a hole and no error at all.
- `TestSettleBatchStopsAfterADecline` adds the second half of the contract. Six hundred payments with the failure first: the fix records the error, cancels, and the surviving workers see `runCtx.Err() != nil` and skip the rest, so `settle` is not called 600 times. Recording the error *without* cancelling would pass the error assertion and fail this one.
- The clean batches pass either way — the defect only exists on the failure path, which is precisely the path a happy-path test never walks.

## Pitfalls

- Recording the error but not cancelling: the batch reports correctly and still burns the acquirer's rate limit on 599 doomed payments.
- Cancelling but not recording: the caller receives `context.Canceled` and never learns which payment the acquirer declined.
- Writing `firstErr` without the mutex: a data race that `-race` will fail the build over.
- Overwriting `firstErr` on every failure: the returned error becomes whichever worker finished last.
