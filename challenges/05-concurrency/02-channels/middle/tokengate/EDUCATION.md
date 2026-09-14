# API Token Bucket Gate

## Intuition

A buffered channel *is* a counting semaphore. Receiving takes a permit, sending returns one, and the capacity is the ceiling. Adding `default` to the receive changes the policy from "block until a permit frees up" to "fail fast" — the same channel, a one-line policy switch.

## Approach

1. Walk `requests` in order.
2. For each, attempt a non-blocking receive from `tokens`.
3. Success appends to `admitted`; `default` appends to `throttled`.
4. Return the two nil-by-default slices.

## Solution

```go
func AdmitRequests(tokens chan struct{}, requests []string) (admitted, throttled []string) {
	for _, r := range requests {
		select {
		case <-tokens:
			admitted = append(admitted, r)
		default:
			throttled = append(throttled, r)
		}
	}
	return admitted, throttled
}
```

## Walkthrough

The bucket holds two tokens and three requests arrive. `r1` receives — one token left. `r2` receives — the bucket is empty. For `r3` the receive is not ready, so `select` takes `default` at once and `r3` is throttled. The caller's refill goroutine can push a token in later; nothing here waited on it.

## Pitfalls

- Writing a bare `<-tokens`: correct-looking, and it hangs the request path the moment the budget is gone.
- Checking `len(tokens) > 0` and then receiving — a classic check-then-act race with the refiller. `select`/`default` is atomic.
- Returning tokens with `tokens <- struct{}{}` after admitting: that makes the bucket a concurrency limiter, not a rate limiter.
- Pre-allocating the result slices, which turns the "nothing throttled" case into a non-nil empty slice.
