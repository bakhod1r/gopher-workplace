# Search Index Rebuild

## Intuition

`stats.Bytes += n` looks atomic and is not: it loads, adds, and stores. Two workers that load the same old value both store their own sum, and one update vanishes. With a thousand documents this shows up as a total that is *almost* right — the worst kind of bug, because it survives casual testing. A mutex around the three-instruction sequence makes it one indivisible step.

## Approach

1. Guard the finished context and the empty corpus; floor `limit` at 1.
2. Derive a cancellable context and `defer cancel()`.
3. `sem := make(chan struct{}, limit)`; per document, `wg.Add(1)`, acquire, then `go`.
4. Inside: defer `wg.Done` and the release, skip if `runCtx.Err() != nil`, call `index`.
5. On error, take the mutex, record `firstErr` once and `cancel()`. On success, take the mutex and fold into `stats`.
6. `wg.Wait()`; return zero stats with the error if there is one, otherwise `stats`.

## Solution

```go
func RebuildIndex(ctx context.Context, docs []string, limit int, index func(context.Context, string) (int, error)) (IndexStats, error) {
	if err := ctx.Err(); err != nil {
		return IndexStats{}, err
	}
	if len(docs) == 0 {
		return IndexStats{}, nil
	}
	if limit < 1 {
		limit = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sem := make(chan struct{}, limit)

	var mu sync.Mutex
	var stats IndexStats
	var firstErr error

	var wg sync.WaitGroup
	for _, doc := range docs {
		wg.Add(1)
		sem <- struct{}{}
		go func(doc string) {
			defer wg.Done()
			defer func() { <-sem }()

			if runCtx.Err() != nil {
				return
			}
			n, err := index(runCtx, doc)

			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				return
			}
			stats.Documents++
			stats.Bytes += n
		}(doc)
	}
	wg.Wait()

	if firstErr != nil {
		return IndexStats{}, firstErr
	}
	if err := ctx.Err(); err != nil {
		return IndexStats{}, err
	}
	return stats, nil
}
```

## Walkthrough

A thousand documents with `limit` 12 means twelve analysers running and 988 documents waiting on `sem <- struct{}{}` — in the *caller's* loop, so no goroutine exists for them yet. Each finished analysis takes the mutex for the length of two additions and releases it, so the lock is held for nanoseconds against milliseconds of analysis: contention is negligible and the totals are exact.

When `bad-7` fails, `cancel()` fires inside the same critical section that records the error. Documents that have not yet started see `runCtx.Err() != nil` and return without analysing anything, and the caller gets `errIndex` rather than a partial index.

## Pitfalls

- `stats.Bytes += n` with no mutex: the race detector fires, and even without it the total silently comes out low.
- Locking before calling `index`: correct, but now exactly one document is analysed at a time.
- Returning the partial `stats` alongside the error: callers cannot tell a finished rebuild from an aborted one.
- Calling `cancel()` without recording `firstErr`: the surviving workers see `context.Canceled` and the real analyser error is lost.
