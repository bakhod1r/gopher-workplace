# Token Bucket

## Intuition

`if remaining > 0 { remaining-- }` is a check-then-act, and check-then-act is only safe when the check and the act are one operation. Making each half atomic does not join them: thirty-two workers can each load `remaining == 1`, each conclude they may proceed, and each decrement. Thirty-two tokens are granted where one was available, and `remaining` ends up at −31.

That is why the overshoot scales with the worker count rather than with the request count, and why it shows up only at peak — you need genuine simultaneity on the last few tokens.

`CompareAndSwap` is the primitive that closes the window. It says "store this new value *only if* the variable still holds the value I based my decision on", and the loop retries when someone got there first. The retry is not a fallback; it is how lock-free algorithms make progress.

## Approach

1. Loop: load `remaining` into a local.
2. If it is not positive, the bucket is empty — stop, grant nothing.
3. Otherwise attempt `CompareAndSwapInt64(&remaining, current, current-1)`.
4. On success, count the grant and stop. On failure, another worker moved the counter, so start again from the new value.

## Solution

```go
// Package tokenbucket — Gopher Workplace challenge.
package tokenbucket

import (
	"sync"
	"sync/atomic"
)

// GrantTokens admits requests against a fixed budget of tokens. Every arriving
// request is offered to the bucket by one of workers goroutines, and the bucket
// must hand out exactly capacity tokens however many requests arrive at once —
// the budget is a hard API quota, not a target.
//
// It returns the number of requests admitted.
//
// Examples:
//
//	GrantTokens(10, 3, 2) => 3
//	GrantTokens(2, 10, 4) => 2
//	GrantTokens(10, 0, 4) => 0
func GrantTokens(requests, capacity, workers int) int {
	if requests <= 0 || capacity <= 0 || workers <= 0 {
		return 0
	}

	remaining := int64(capacity)
	var granted int64
	var wg sync.WaitGroup

	chunk := (requests + workers - 1) / workers
	for start := 0; start < requests; start += chunk {
		end := start + chunk
		if end > requests {
			end = requests
		}

		wg.Add(1)
		go func(count int) {
			defer wg.Done()
			for i := 0; i < count; i++ {
				for {
					current := atomic.LoadInt64(&remaining)
					if current <= 0 {
						break
					}
					if atomic.CompareAndSwapInt64(&remaining, current, current-1) {
						atomic.AddInt64(&granted, 1)
						break
					}
				}
			}
		}(end - start)
	}

	wg.Wait()
	return int(granted)
}
```

## Walkthrough

- Every single-worker case passes with the bug in place. With one goroutine nothing can run between the check and the decrement, so the window never opens — which is exactly why this reaches production from a unit-tested branch.
- `TestGrantTokensNeverOverGrants` sweeps capacities of 1, 100 and 10,000 against 200,000 requests with up to 32 workers. The buggy bucket over-grants by a handful of tokens every run: small enough to look like a rounding error on the invoice, expensive enough to matter.
- `go test -race` is clean before and after. Both the load and the add are atomic; the defect is that they are two operations.
- With the CAS loop, a worker only decrements from the exact value it inspected. If someone else spent that token first, the swap fails, the loop re-reads, and the decision is made again against reality.

## Pitfalls

- Decrementing first and refunding when the result goes negative (`if atomic.AddInt64(&remaining, -1) < 0 { atomic.AddInt64(&remaining, 1) }`). It never over-grants and is a legitimate design — but the counter dips below zero in between, so any other reader of `remaining` sees a value that never legitimately existed.
- Using `atomic.AddInt64(&remaining, -1)` and treating a non-negative result as a grant: correct for the count, but the same transient negative dip, and the refund is easy to forget.
- Guarding the whole check-and-spend with a mutex. Correct, and on a hot admission path it turns a lock-free instruction into a contended lock — measure before accepting it.
- Writing the CAS loop but breaking on failure instead of retrying, which silently drops grants the bucket could have made.
- Concluding from a clean `-race` run that atomics were used correctly. The detector finds unsynchronised access, not broken invariants.
