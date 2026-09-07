# Push Notification Fan-Out

## Intuition

Most concurrency examples cancel everything on the first error. A broadcast is the opposite: failure is *expected* and per-item, so the pattern is "collect outcomes", not "abort siblings". The concurrency machinery is the same semaphore; only the error policy changes.

## Approach

1. Start with `delivered` and `failed` as empty non-nil slices; return early for no tokens.
2. Floor `limit` at 1 and build `sem := make(chan struct{}, limit)`.
3. For each token: `wg.Add(1)`, acquire a slot, launch a goroutine that defers `wg.Done` and the release.
4. Inside: call `push`; append the token to `failed` or `delivered` under a single mutex.
5. `wg.Wait()`, sort both slices, return the report.

## Solution

```go
func FanOutPush(tokens []string, limit int, push func(token string) error) PushReport {
	delivered := []string{}
	failed := []string{}
	if len(tokens) == 0 {
		return PushReport{Delivered: delivered, Failed: failed}
	}
	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)

	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, token := range tokens {
		wg.Add(1)
		sem <- struct{}{}
		go func(token string) {
			defer wg.Done()
			defer func() { <-sem }()

			err := push(token)

			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed = append(failed, token)
				return
			}
			delivered = append(delivered, token)
		}(token)
	}
	wg.Wait()

	sort.Strings(delivered)
	sort.Strings(failed)
	return PushReport{Delivered: delivered, Failed: failed}
}
```

## Walkthrough

With 600 tokens and `limit` 8, the loop takes a slot, spawns a pusher and repeats; on the ninth token the buffer is full and the loop blocks until a push finishes. So at most eight goroutines exist at once — the semaphore caps memory as well as gateway connections.

Every one of the 600 tokens is pushed exactly once, including the 120 stale ones, because the failure path only appends to `failed` and returns. The counter test would catch any implementation that short-circuits on the first rejection.

## Pitfalls

- Appending under no lock: `append` reads the length, writes the backing array, and rewrites the header — three racing steps, and the race detector will say so.
- Holding the mutex across the `push` call: the notification then goes out one device at a time, and the semaphore becomes decorative.
- Cancelling on the first error out of habit: most devices never get the notification.
- Returning nil slices instead of `[]string{}`: the empty case fails a `reflect.DeepEqual` comparison.
