# Clickstream Enrichment Resequencer

## Intuition

A pool destroys order — that is the price of parallelism. If a downstream stage needs order back, somebody has to buy it, and the cheapest way is a small buffer keyed by sequence number. Event 7 finishing before event 4 is not a problem; it just sits in the map until 4, 5 and 6 have gone out. The buffer only ever holds what is genuinely in flight, so it stays bounded by the worker count in practice.

## Approach

1. Guard the finished context and the empty stream; floor `workers` at 1.
2. Derive a cancellable context, `defer cancel()`.
3. Feeder goroutine sends `{seq, event}` jobs, cancel-aware, then closes the channel.
4. Pool: `workers` goroutines calling `enrich` and sending `{seq, record}` on `results`; on error record `firstErr` once and `cancel()`.
5. Closer goroutine: `wg.Wait(); close(results)`.
6. Collector on the caller's goroutine: keep `next` and `pending map[int]string`; store each arrival, then flush every consecutive sequence by calling `deliver` and appending to `out`.
7. Return the first error, or `out`.

## Solution

```go
func EnrichStream(ctx context.Context, events []string, workers int, enrich func(context.Context, string) (string, error), deliver func(string) string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, nil
	}
	if workers < 1 {
		workers = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	type job struct {
		seq   int
		event string
	}
	type result struct {
		seq    int
		record string
	}

	jobs := make(chan job)
	go func() {
		defer close(jobs)
		for i, e := range events {
			select {
			case jobs <- job{seq: i, event: e}:
			case <-runCtx.Done():
				return
			}
		}
	}()

	results := make(chan result)

	var mu sync.Mutex
	var firstErr error

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if runCtx.Err() != nil {
					continue
				}
				record, err := enrich(runCtx, j.event)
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
				case results <- result{seq: j.seq, record: record}:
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

	out := make([]string, 0, len(events))
	pending := make(map[int]string)
	next := 0
	for r := range results {
		pending[r.seq] = r.record
		for {
			record, ok := pending[next]
			if !ok {
				break
			}
			out = append(out, deliver(record))
			delete(pending, next)
			next++
		}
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
	return out, nil
}
```

## Walkthrough

Nine workers on 700 events complete in whatever order the scheduler decides. Suppose sequences 3, 1 and 0 arrive in that order: 3 goes into `pending` and nothing flushes, 1 joins it, then 0 arrives and the inner loop delivers 0 and 1 and stops at 2, which is still being enriched. `deliver` therefore sees a strictly increasing sequence — the test records its arguments in an unguarded slice, which is safe precisely because the collector is one goroutine, and `-race` confirms it.

On a failure the pool cancels; the feeder stops, the workers drain out, `results` closes, and the collector's `range` ends with a partial buffer that is simply discarded in favour of the error.

## Pitfalls

- Calling `deliver` inside the workers: fast, parallel, and completely out of order — plus a race if `deliver` touches shared state.
- Collecting into a `[]string` indexed by `seq` and delivering afterwards: correct output, but nothing is delivered until the whole stream is enriched, which defeats streaming.
- Forgetting `delete(pending, next)`: the buffer grows to the size of the stream instead of the in-flight window.
- Breaking out of the collector loop on error without draining `results`: workers stay blocked on their sends and leak.
