# Bounded Fan-out

## Intuition

`for … { go … }` gives you exactly as much parallelism as the input happens to contain. For a customer-supplied batch that is not a design, it is a promise to launch whatever they send: 50_000 goroutines, 50_000 simultaneous downstream calls, and a throttling response that affects every other request this service is serving.

The `limit` parameter is already the answer; it is simply never used. A buffered channel of that capacity turns it into a real ceiling: acquire a slot *before* starting the goroutine, so the loop itself blocks and the goroutines are never created faster than the work drains.

Acquiring inside the goroutine would also cap the concurrent *calls*, but it would still create every goroutine up front — the memory and scheduler cost stay, and the test that watches the goroutine count during the batch is what forces the distinction.

## Approach

1. Make a `chan struct{}` with capacity `limit`.
2. Send into it in the loop, before `go` — that is the throttle.
3. Release the slot with `defer` inside the goroutine, alongside `wg.Done`.

## Solution

```go
sem := make(chan struct{}, limit)
for i, item := range items {
	sem <- struct{}{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { <-sem }()
		out[i] = do(item)
	}()
}
```

## Walkthrough

- `TestProcessKeepsItemOrder` passes with the bug: ordering was never the problem, and index writes into a preallocated slice are already correct.
- `TestConcurrencyCeilingHolds` measures the peak with an atomic gauge and a CAS loop, so the breach is observed rather than inferred.
- `TestSingleSlotSerialises` is the sharpest case — any overlap at all fails.
- `TestGoroutinesStayBoundedDuringTheBatch` samples `runtime.NumGoroutine()` *while* the batch runs, which is what rules out acquiring the slot inside the goroutine.
- The generous slack (`limit + 512`) keeps the assertion about the design, not about the runtime's exact bookkeeping.

## Pitfalls

- Unbounded `go` in a loop over external input — the defect here.
- Acquiring the slot inside the goroutine: the calls are capped, the goroutines are not.
- Sizing the semaphore from `len(items)`: a limit that is not a limit.
- Releasing the slot without `defer`: a panicking `do` then shrinks the ceiling permanently.
