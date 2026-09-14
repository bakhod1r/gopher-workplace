# CDN Upload Semaphore

## Intuition

A semaphore protects a *region*, not a moment. Acquiring a slot and immediately dropping it means every goroutine is admitted the instant it starts, and the buffered channel becomes an elaborate no-op: it briefly limits how fast goroutines are *created*, and not at all how many are *running*.

The tell is the shape of the code: `<-sem` sits above the work rather than in a `defer` below it.

## Approach

1. Register the release as a `defer` immediately after entering the goroutine: `defer func() { <-sem }()`.
2. Do the upload afterwards, while the slot is still held.
3. Keep the acquire in the caller's loop, before `go` — that is what also bounds the number of live goroutines.

## Solution

```go
// Package uploadsemaphore — Gopher Workplace challenge.
package uploadsemaphore

import "sync"

// UploadAssets uploads every asset, keeping at most limit uploads in flight so
// the CDN's per-account connection cap is never breached, and returns each
// asset's URL in input order. A limit of zero or less means unlimited.
//
// Examples:
//
//	UploadAssets(["a" "b"], 1, upload) => ["cdn:a" "cdn:b"]
//	UploadAssets(["a"], 5, upload)     => ["cdn:a"]
//	UploadAssets(nil, 2, upload)       => []
func UploadAssets(assets []string, limit int, upload func(asset string) string) []string {
	out := make([]string, len(assets))
	if len(assets) == 0 {
		return []string{}
	}
	if limit < 1 {
		limit = len(assets)
	}

	sem := make(chan struct{}, limit)

	var wg sync.WaitGroup
	for i, asset := range assets {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, asset string) {
			defer wg.Done()
			defer func() { <-sem }()
			out[i] = upload(asset)
		}(i, asset)
	}
	wg.Wait()

	return out
}
```

## Walkthrough

Every correctness test passes in both versions — the URLs and their order never depended on the semaphore. Only `TestUploadAssetsNeverExceedsLimit` can tell them apart, and it is built so the verdict is not left to chance:

- The injected upload counts how many callers are inside it and, the moment that count exceeds `limit`, closes a gate that releases everybody. In the broken version all six goroutines enter at once, the gate opens, and `peak` is recorded as 6 against a limit of 2.
- In the fixed version the count never passes 2, so the gate is never closed; each pair simply waits out the 150 ms bound and returns. `peak` stays at 2 and the test passes.

That is the general recipe for a concurrency-limit test: make the failing behaviour *self-triggering* rather than hoping the scheduler overlaps two goroutines while you watch.

## Pitfalls

- `<-sem` as the last statement of the goroutine instead of a `defer`: a panic in `upload` then leaks a slot permanently, and the uploader slowly throttles itself to zero.
- Moving the acquire inside the goroutine: the limit on in-flight uploads holds, but all N goroutines are created at once — a memory problem instead of a connection problem.
- Replacing the semaphore with a worker pool and calling it fixed: fine, but it is a rewrite, not the one-line defect, and the pool has to preserve the ordered writes.
- Trusting a test that merely samples a live counter: without the gate, a broken limiter can pass on a fast machine.
