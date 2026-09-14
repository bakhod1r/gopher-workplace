# Upload Semaphore

## Intuition

A counting semaphore is not a ritual, it is an interval. The permit has to be held for exactly as long as the resource is in use. Acquire, release, then do the work is the same as doing the work with no semaphore at all — every goroutine passes through the channel in a nanosecond and then piles into the upload together.

The failure is invisible in a small test and invisible in a code review that checks only "is there an acquire and a matching release?" It shows up as the store's throttler rejecting the batch, which looks like the store's fault.

## Approach

1. Acquire the permit with `slots <- struct{}{}`.
2. Release it with `defer func() { <-slots }()` — so it is returned after the upload, and even if the upload panics.
3. Do the upload between the two.

## Solution

```go
// Package uploadsemaphore — Gopher Workplace challenge.
package uploadsemaphore

import "sync"

// UploadAll uploads every file and returns the number of bytes accepted. The
// object store throttles hard above a handful of parallel uploads, so at most
// limit uploads may be in flight at any instant.
//
// Examples:
//
//	UploadAll([]string{"a", "bb"}, 2, size) => 3
//	UploadAll(nil, 4, size)                 => 0
//	UploadAll([]string{"a"}, 0, size)       => 0
func UploadAll(files []string, limit int, upload func(string) int) int {
	if len(files) == 0 || limit <= 0 {
		return 0
	}

	slots := make(chan struct{}, limit)
	var mu sync.Mutex
	total := 0
	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1)
		go func(file string) {
			defer wg.Done()

			slots <- struct{}{}
			defer func() { <-slots }()
			bytes := upload(file)

			mu.Lock()
			total += bytes
			mu.Unlock()
		}(file)
	}

	wg.Wait()
	return total
}
```

## Walkthrough

- Every table case passes with the bug in place: with three files and a limit of sixteen, or with a limit nobody is near, an unenforced limit and an enforced one behave identically.
- `TestUploadAllRespectsLimit` makes concurrency observable instead of timed. The uploader increments an in-flight gauge, records the peak, and parks every caller on a gate until `limit` uploads are simultaneously inside. With the correct implementation the fourth upload closes the gate, all four proceed, and the peak is exactly four.
- With the permit released early, all 5,000 goroutines walk straight into `upload`, the gauge climbs into the thousands, and the assertion reports the real peak.
- Note that the fix also has to be `defer`red rather than placed after the call: a panicking upload would otherwise keep its permit forever, and after `limit` panics the uploader deadlocks with every goroutine blocked on the acquire.

## Pitfalls

- Releasing right after the acquire, which is this bug — the classic result of moving lines around to "group the channel operations together".
- Releasing without `defer`, which is correct until the first panic and then wedges the whole uploader.
- Acquiring outside the goroutine (in the loop body): that bounds *spawning*, not uploading, and the goroutines still all run at once once they start.
- Using `limit` as the channel buffer but also buffering the work channel, so the real parallelism is the sum of the two.
- Judging the fix by wall-clock time. Peak in-flight count is the thing being constrained, so it is the thing to measure.
