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
	// CHANGE CODE BELOW THIS LINE
	for r := range results {
		if r.err != nil {
			return nil, r.err
		}
		out[r.seq] = r.receipt
	}
	// CHANGE CODE ABOVE THIS LINE

	return out, nil
}
