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
				// CHANGE CODE BELOW THIS LINE
				receipt, err := settle(runCtx, payments[i])
				if err != nil {
					continue
				}
				out[i] = receipt
				// CHANGE CODE ABOVE THIS LINE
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
