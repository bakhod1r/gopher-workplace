# Push Fan-Out Goroutine Budget

## Intuition

`sem <- struct{}{}` blocks whoever executes it. Put it inside the goroutine and the thing being throttled is the goroutine's *work*: the caller's loop runs to completion immediately, creating one goroutine per token, and 19 996 of them sit blocked on the semaphore. Put it before `go` and the caller itself blocks, so a new goroutine is only created when there is a free slot for it.

Both versions honour the gateway limit. Only one of them survives a broadcast to the whole install base.

## Approach

1. Move the acquire out of the goroutine and into the loop body, immediately before `go`.
2. Keep the release as the goroutine's `defer` — it must fire on every exit path, including the rejected-token return.
3. Everything else stays: the `wg.Add(1)` before the acquire, the mutex around the counter, and the skip-on-error behaviour.

## Solution

```go
// Package pushspawn — Gopher Workplace challenge.
package pushspawn

import "sync"

// FanOutPush sends one notification to every device token with at most limit
// pushes in flight, using a buffered channel as a counting semaphore, and
// reports how many tokens accepted it.
//
// The device list is the whole install base — millions of tokens — so the
// limit has to bound live goroutines, not merely live gateway calls.
//
// Examples:
//
//	FanOutPush(["a" "b"], 1, push) => 2
//	FanOutPush(["gone-a"], 2, push) => 0
//	FanOutPush(nil, 2, push)        => 0
func FanOutPush(tokens []string, limit int, push func(token string) error) int {
	if len(tokens) == 0 {
		return 0
	}
	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)

	var mu sync.Mutex
	delivered := 0

	var wg sync.WaitGroup
	for _, token := range tokens {
		wg.Add(1)
		sem <- struct{}{}
		go func(token string) {
			defer wg.Done()
			defer func() { <-sem }()

			if err := push(token); err != nil {
				return
			}
			mu.Lock()
			delivered++
			mu.Unlock()
		}(token)
	}
	wg.Wait()

	return delivered
}
```

## Walkthrough

- Every table case passes in both versions. Six tokens do not care where the acquire lives.
- `TestFanOutPushBoundsLiveGoroutines` makes the difference observable: each injected push parks until the test releases it, so whatever the fan-out has spawned stays alive and countable. The broken version reaches twenty thousand goroutines within milliseconds; the fixed version sits at `limit` plus the caller and the test's own goroutine.
- The test then releases everybody and checks the result is still 20 000 — the fix must not change the outcome, only the resource profile.
- Note the ordering in the fixed loop: `wg.Add(1)` *then* acquire. Adding after the acquire would still be correct here, but adding inside the goroutine never is — `wg.Wait()` could run before the counter was raised.

## Pitfalls

- "It passed on my machine": 20 000 goroutines is about 80 MB of stacks. It passes locally and OOMs on a broadcast to the real install base.
- Moving the release out of the `defer` as well: a rejected token then returns without giving its slot back, and the sender throttles itself to a standstill.
- Replacing the semaphore with a fixed worker pool: also correct, but that is a redesign rather than the planted one-line defect.
- Counting deliveries with `delivered++` outside the mutex: a race, and a count that is quietly too low.
