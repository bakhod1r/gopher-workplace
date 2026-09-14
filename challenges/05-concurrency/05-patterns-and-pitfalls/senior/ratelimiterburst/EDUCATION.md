# Gateway Concurrency Limiter

## Intuition

A counting semaphore limits concurrency because the send *blocks* when the buffer is full. Wrapping that send in a `select` with a `default` removes the only mechanism it has: when the limiter is full the `default` fires and the request goes upstream anyway, without a slot.

The shape is seductive because it looks defensive — "don't block, keep the gateway responsive" — and it produces perfectly correct responses. The only casualty is the upstream, which sees thirty-two concurrent connections where it agreed to three.

## Approach

1. Use a plain blocking send: `sem <- struct{}{}`.
2. Register the release immediately afterwards with `defer func() { <-sem }()`, so it fires on every exit path including a panic.
3. Nothing else changes: each goroutine still owns `out[i]`, so ordering needs no lock.

## Solution

```go
// Package ratelimiterburst — Gopher Workplace challenge.
package ratelimiterburst

import "sync"

// CallUpstream issues every outbound request through the gateway's concurrency
// limiter and returns the responses in request order.
//
// The upstream contract allows limit concurrent connections and drops anything
// above it, so the limiter is load-bearing: a request must wait for a free slot
// rather than proceeding without one.
//
// Examples:
//
//	CallUpstream(["a" "b"], 1, call) => ["resp:a" "resp:b"]
//	CallUpstream(["a"], 4, call)     => ["resp:a"]
//	CallUpstream(nil, 2, call)       => []
func CallUpstream(requests []string, limit int, call func(string) string) []string {
	if len(requests) == 0 {
		return []string{}
	}
	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)
	out := make([]string, len(requests))

	var wg sync.WaitGroup
	for i, req := range requests {
		wg.Add(1)
		go func(i int, req string) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			out[i] = call(req)
		}(i, req)
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- Every correctness case passes in both versions: with two requests and a limit of one, the `default` branch is never taken, and the responses are identical regardless.
- `TestCallUpstreamHoldsTheLimit` issues 32 requests with a limit of 3. In the broken version three goroutines take slots and the other 29 fall through the `default`; the injected call sees `live > 3`, opens its gate, and the recorded peak of 32 fails the assertion.
- With the blocking send, only three calls are ever in flight; the gate is never opened, each trio waits out its 150 ms bound, and the peak stays at 3.
- Note that the acquire happens *inside* the goroutine here, which is what this function documents. That bounds concurrent calls but not live goroutines — a separate trade-off, and the reason a large request list should acquire before `go` instead.

## Pitfalls

- Keeping the `default` and adding a counter of "requests that skipped the limiter": now you can measure the outage you are causing.
- Replacing `default` with a timeout case: the request still proceeds without a slot, just later.
- Releasing the slot outside a `defer`: a panic in `call` leaks a slot and the gateway slowly throttles itself to zero.
- Trusting a probe that samples a live counter without forcing the overlap: a broken limiter can pass on a fast machine.
