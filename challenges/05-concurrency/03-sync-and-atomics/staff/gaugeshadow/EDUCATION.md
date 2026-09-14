# Lock-Free Runtime Gauge

## Intuition

Atomicity is a property of an *access*, not of a variable. Writing with `atomic.StoreInt64` and reading with a plain field read gives you exactly half a protocol: the write publishes correctly and the read is free to observe a stale, cached, or register-held value for as long as the compiler likes.

## Approach

1. Note that `Set` and `Add` use the atomic package.
2. `Get` reads the field directly.
3. Pair it: `atomic.LoadInt64(&g.value)`.

## Solution

```go
func (g *Gauge) Get() int64 {
	// CHANGE CODE BELOW THIS LINE
	return atomic.LoadInt64(&g.value)
	// CHANGE CODE ABOVE THIS LINE
}
```

## Walkthrough

With 100_000 concurrent `Add` calls and a scraper per core, the buggy `Get` races every one of them: `-race` reports the mixed atomic/plain access on `g.value` immediately. Beyond the detector, a plain read inside a polling loop can legally be hoisted so the admission controller never sees the depth change at all — a gauge that is stuck rather than merely stale. `atomic.LoadInt64` costs the same instruction on amd64 and arm64, keeps the operation allocation-free, and makes the read a proper acquire that pairs with every store.

## Pitfalls

- Adding a mutex to `Get` alone: it does not pair with the atomic writers, so the race stands.
- Switching the field to `atomic.Int64` and leaving `Get` returning `g.value` — the same bug in newer syntax; the accessor is what matters.
- "It is only a metric": a torn or stale depth feeds the admission controller, which sheds the wrong load.
- Assuming a 64-bit read is atomic on your architecture; the Go memory model, not the CPU, is what defines the program's behaviour.
