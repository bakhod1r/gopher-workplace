# Per-Tenant Export Bulkhead

## Intuition

A bulkhead is a semaphore per partition. The trick is not the semaphore — that is the same buffered channel as always — it is the map that holds one per tenant, and the fact that the map must be finished being written before any goroutine touches it. Build it in one pass over the jobs, then only read.

## Approach

1. Guard the finished context and the empty queue; floor `perTenant` at 1.
2. First pass: for each distinct tenant, create `make(chan struct{}, perTenant)`.
3. Derive a cancellable context, `defer cancel()`.
4. For each job: `wg.Add(1)`, acquire that tenant's slot, then launch a goroutine that defers `wg.Done` and the slot release, checks `runCtx.Err()`, calls `export`, and writes `out[i]`.
5. Record the first error under a mutex and `cancel()`.
6. `wg.Wait()` and return.

## Solution

```go
func RunExports(ctx context.Context, jobs []ExportJob, perTenant int, export func(context.Context, ExportJob) (string, error)) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(jobs) == 0 {
		return nil, nil
	}
	if perTenant < 1 {
		perTenant = 1
	}

	bulkheads := make(map[string]chan struct{})
	for _, j := range jobs {
		if _, ok := bulkheads[j.Tenant]; !ok {
			bulkheads[j.Tenant] = make(chan struct{}, perTenant)
		}
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	out := make([]string, len(jobs))

	var mu sync.Mutex
	var firstErr error

	var wg sync.WaitGroup
	for i, job := range jobs {
		sem := bulkheads[job.Tenant]
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, job ExportJob) {
			defer wg.Done()
			defer func() { <-sem }()

			if runCtx.Err() != nil {
				return
			}
			receipt, err := export(runCtx, job)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				mu.Unlock()
				return
			}
			out[i] = receipt
		}(i, job)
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

With 90 jobs round-robining across three tenants and `perTenant` 3, the loop blocks on `sem <- struct{}{}` only when *that tenant* already has three exports running. Tenant `acme` filling its bulkhead does not stop `globex` jobs from starting, which is the whole point: the per-tenant peak counters in the test never exceed 3, while the global concurrency happily sits at 9.

Because each goroutine owns `out[i]`, the receipts stay in the caller's job order without any sorting or locking.

## Pitfalls

- Creating the semaphore lazily inside the loop's goroutine: concurrent map writes, which Go detects and kills the process for.
- One shared semaphore for everyone: that is a pool, not a bulkhead — a single tenant can still consume every slot.
- Releasing the slot only on the success path: a cancelled or failed job leaks a slot and that tenant slowly grinds to a halt.
- Blocking on the acquire without ever cancelling: fine here because every holder eventually returns, but if the slot were held across an uncancellable wait the whole tenant would deadlock.
