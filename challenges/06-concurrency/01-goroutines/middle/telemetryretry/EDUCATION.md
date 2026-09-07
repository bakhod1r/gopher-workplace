# Telemetry Retry

## Intuition

Two independent things are happening: the sinks are parallel to each other, and the attempts within one sink are strictly sequential. Map that shape directly — a goroutine per sink, a plain `for` loop inside it. Nothing about a retry belongs in the coordinating function.

## Approach

1. `used := make([]int, len(sinks))` up front; its length also gives the empty case its `[]int{}`.
2. Return immediately if `maxAttempts <= 0` — nothing is flushed.
3. One goroutine per sink, receiving `i` and `sink` as parameters.
4. Loop `attempt` from 1 to `maxAttempts`: store the attempt into `used[i]`, call `send`, and return on success.
5. `wg.Wait()` and return the slice.

## Solution

```go
// Package telemetryretry — Gopher Workplace challenge.
package telemetryretry

import "sync"

func FlushSinks(sinks []string, maxAttempts int, send func(sink string, attempt int) error) []int {
	used := make([]int, len(sinks))
	if maxAttempts <= 0 {
		return used
	}
	var wg sync.WaitGroup
	for i, sink := range sinks {
		wg.Add(1)
		go func(i int, sink string) {
			defer wg.Done()
			for attempt := 1; attempt <= maxAttempts; attempt++ {
				used[i] = attempt
				if err := send(sink, attempt); err == nil {
					return
				}
			}
		}(i, sink)
	}
	wg.Wait()
	return used
}
```

## Walkthrough

- `all_first_try` consumes one attempt per sink; the call counter reads 2, matching the sum of the result.
- `one_needs_a_retry` shows the retry is local: `kafka` still reports 1 even though `s3` looped twice.
- `exhausts_attempts` stops at the ceiling — 3 attempts, no success, and `used[1]` stays 3.
- `no_attempts_allowed` never calls `send`, which the zero call count proves.
- `no_sinks` returns `make([]int, 0)`, a non-nil empty slice, so the caller can range over it safely.

## Pitfalls

- Appending results instead of writing `used[i]` — the order then follows completion, not input.
- Writing `used[i]++` after the call, which loses the count on the final failing attempt unless you are careful.
- Retrying in the caller by re-running `FlushSinks`, which re-flushes the sinks that already succeeded.
- Forgetting the `maxAttempts <= 0` guard and looping `for attempt := 1; attempt <= 0` — harmless here, but the guard is what documents the contract.
