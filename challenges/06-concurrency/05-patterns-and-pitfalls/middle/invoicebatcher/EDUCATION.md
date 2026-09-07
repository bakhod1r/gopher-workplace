# Ledger Invoice Batcher

## Intuition

Two patterns stack here. Batching turns N invoices into ceil(N/size) units of work; fan-out runs those units at once. The batch index is the key that keeps everything ordered: batch `i` writes `results[i]`, and flattening the results in index order reproduces the original invoice order for free.

## Approach

1. Guard: return `ctx.Err()` if the caller already gave up; return `nil, nil` for an empty run.
2. Normalise `size` — anything below 1 means a single batch.
3. Slice `invoices` into `batches`, clamping the last end index.
4. Derive a cancellable context, `defer cancel()`.
5. Fan out one goroutine per batch; on error take a mutex, record `firstErr` once and `cancel()`.
6. `wg.Wait()`, return the first error if any, otherwise flatten `results` in order.

## Solution

```go
func PostBatches(ctx context.Context, invoices []Invoice, size int, post func(context.Context, []Invoice) ([]string, error)) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(invoices) == 0 {
		return nil, nil
	}
	if size < 1 {
		size = len(invoices)
	}

	var batches [][]Invoice
	for i := 0; i < len(invoices); i += size {
		end := i + size
		if end > len(invoices) {
			end = len(invoices)
		}
		batches = append(batches, invoices[i:end])
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([][]string, len(batches))

	var mu sync.Mutex
	var firstErr error

	var wg sync.WaitGroup
	for i, batch := range batches {
		wg.Add(1)
		go func(i int, batch []Invoice) {
			defer wg.Done()
			if runCtx.Err() != nil {
				return
			}
			ids, err := post(runCtx, batch)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				mu.Unlock()
				return
			}
			results[i] = ids
		}(i, batch)
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	out := make([]string, 0, len(invoices))
	for _, ids := range results {
		out = append(out, ids...)
	}
	return out, nil
}
```

## Walkthrough

Five invoices with `size` 2 produce batches `[a b] [c d] [e]`. Three goroutines start; each writes its own `results` slot, so there is no shared mutable state except `firstErr`, which the mutex protects. When batch `[a bad-1]` is rejected, the goroutine sets `firstErr` and cancels — the third goroutine sees `runCtx.Err() != nil` and never calls the ledger. `wg.Wait()` still returns only when every goroutine has finished, so nothing outlives the call.

## Pitfalls

- Appending to a shared `out` slice from the goroutines: a data race, and the receipt order becomes whatever the scheduler decided.
- Forgetting `defer cancel()`: the derived context leaks until the parent is cancelled, which for a background parent is forever.
- Cancelling without recording the error, then returning `runCtx.Err()`: callers see `context.Canceled` instead of the real ledger rejection.
- Computing `end` as `i+size` without clamping panics on the last, short batch.
