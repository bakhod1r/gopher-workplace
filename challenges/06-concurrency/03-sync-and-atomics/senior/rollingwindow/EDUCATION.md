# Rolling Window

## Intuition

Go has no atomic *variables*, only atomic *operations*. A field is safe exactly when every access goes through the atomic API — and a single plain read, tucked inside an accumulation loop, is enough to make the program racy.

`Bucket` already shows the correct protocol for exactly this field. `Sum` reads the same words with `total += w.buckets[i]`, which is an ordinary load racing with every `Observe` in flight.

Worth noting what the fix does *not* buy: even with atomic loads, `Sum` reads the four buckets at four different instants, so the total is not a consistent snapshot of one moment. For a rate limiter that is the intended trade — an approximate sum with no lock beats an exact sum that serialises every request.

## Approach

1. Find every access to `w.buckets`.
2. `Observe` uses `AddInt64`, `Reset` uses `StoreInt64`, `Bucket` uses `LoadInt64`.
3. `Sum` must therefore accumulate `atomic.LoadInt64(&w.buckets[i])`.

## Solution

```go
func (w *Window) Sum() int64 {
	var total int64
	for i := 0; i < Buckets; i++ {
		total += atomic.LoadInt64(&w.buckets[i])
	}
	return total
}
```

## Walkthrough

- Every case in `TestWindow` passes with the bug: with one goroutine there is nothing to race against, and the plain read returns the right number.
- `TestLimiterSumsDuringTraffic` runs 16 observers against 4 summing readers; the detector reports the read in `Sum` racing with the `AddInt64` in `Observe`, and the run fails.
- The final assertion (`16 × 500 == 8000`) is taken after `wg.Wait()`, so the fixed version is checked for exactness, not merely for race-freedom.
- `Reset` and `Bucket` were correct all along — they are the model the fix copies.

## Pitfalls

- Believing a naturally aligned 64-bit read is "safe enough": the race is defined by the memory model, not by whether the word can tear.
- Adding a mutex only to `Sum`, which does not synchronise with the atomic writers at all.
- Switching the array to `[Buckets]atomic.Int64` and then copying the array anywhere — atomics must not be copied.
- Expecting the summed total to be a point-in-time snapshot; if you need that, you need a different design, not a different load.
