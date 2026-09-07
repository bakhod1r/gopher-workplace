# Cold Storage Shard Backup

## Intuition

Fan-out and fan-in are one shape read in two directions: many workers pulling from a single input channel, many workers pushing into a single output channel. The only hard part is knowing when the output is finished — no worker can decide that alone, so a separate goroutine waits for all of them and closes the channel.

## Approach

1. Guard the finished context and the empty shard list.
2. Floor `workers` at 1 and derive a cancellable context.
3. Feeder goroutine: send each shard on `jobs`, aborting on `runCtx.Done()`, then `close(jobs)`.
4. Worker goroutines: `for shard := range jobs`, call `upload`, send a `ShardUpload` on `results`, or record the first error and cancel.
5. Closer goroutine: `wg.Wait()` then `close(results)`.
6. Collect `results` on the caller's goroutine, then sort by `Shard`.

## Solution

```go
func BackupShards(ctx context.Context, shards []string, workers int, upload func(context.Context, string) (int, error)) ([]ShardUpload, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(shards) == 0 {
		return nil, nil
	}
	if workers < 1 {
		workers = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan string)
	results := make(chan ShardUpload)

	go func() {
		defer close(jobs)
		for _, shard := range shards {
			select {
			case jobs <- shard:
			case <-runCtx.Done():
				return
			}
		}
	}()

	var mu sync.Mutex
	var firstErr error

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for shard := range jobs {
				if runCtx.Err() != nil {
					continue
				}
				n, err := upload(runCtx, shard)
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
						cancel()
					}
					mu.Unlock()
					continue
				}
				select {
				case results <- ShardUpload{Shard: shard, Bytes: n}:
				case <-runCtx.Done():
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]ShardUpload, 0, len(shards))
	for r := range results {
		out = append(out, r)
	}

	mu.Lock()
	err := firstErr
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Shard < out[j].Shard })
	return out, nil
}
```

## Walkthrough

With 120 shards and 7 workers, the feeder blocks on the unbuffered `jobs` channel until a worker is free, so the queue never materialises in memory. Each worker sends its result and immediately takes the next shard. The caller's `for r := range results` loop drains concurrently, which is what keeps the unbuffered `results` channel moving. When the last worker returns, `wg.Wait()` unblocks, `results` closes, and the collector loop ends — a clean shutdown with no goroutine left behind.

## Pitfalls

- Collecting after `wg.Wait()` on the same goroutine: the workers block sending into `results` that nobody reads, and the program deadlocks.
- Closing `results` inside a worker: the remaining workers send on a closed channel and panic.
- Returning without draining `results` after an error: the still-running workers block forever on their sends. The `select` on `runCtx.Done()` in the send is what makes an early exit safe.
- Comparing unsorted fan-in output in a test: it passes locally and fails in CI.
