# Span Export Window

## Intuition

A counting semaphore built from a buffered channel is one of Go's neatest idioms, and it has exactly one rule: **the slot is held for the whole duration of the thing being limited.** Acquire before the work, release after it. The channel's buffer length is then, by construction, the number of concurrent workers.

Move the release to the top of the goroutine and the idiom quietly inverts. The slot now covers only the goroutine's *start-up*, not its work, so the producer loop is throttled by nothing but the scheduler. It reads as a semaphore, it counts like a semaphore, and it limits nothing: for 100,000 spans you get 100,000 live goroutines, all inside `export`, and the collector — which was the whole reason for the limit — sees far more concurrent connections than it will accept.

This is why the bug survives review. The acquire is in the right place, the release is present and correctly paired, `wg.Wait()` is correct, and every span really is exported exactly once. Only the *instant* of the release is wrong, and only a test that samples concurrency while the work runs can see it.

## Approach

1. Keep the acquire (`slots <- struct{}{}`) in the producer loop, before `go` — that is what makes the loop itself block once the window is full.
2. In the goroutine, do the work first and release the slot only when it is done.
3. Use `defer` for both, remembering LIFO order: `defer wg.Done()` registered first runs last, so `defer func(){ <-slots }()` registered after it releases the slot before `wg.Done()` — either ordering is safe here as long as both happen after `export`.
4. `wg.Wait()` after the range loop still guarantees the last exports have finished.

## Solution

```go
// Package spanbuffer — Gopher Workplace challenge.
package spanbuffer

import "sync"

// Span is one trace span waiting to be exported.
type Span struct {
	TraceID string
	Millis  int64
}

// Export pumps every span from in to export, running at most window exports
// concurrently. The window is what protects the collector: it is sized from the
// downstream connection limit, and exceeding it drops spans on the floor at the
// far end. Export returns once every span has been exported.
//
// Examples:
//
//	Export(in, sink, 4) => every span reaches sink, at most 4 at a time
//	Export(in, sink, 0) => window collapses to 1
func Export(in <-chan Span, export func(Span), window int) {
	if window < 1 {
		window = 1
	}
	slots := make(chan struct{}, window)
	var wg sync.WaitGroup

	for s := range in {
		slots <- struct{}{}
		wg.Add(1)
		go func(s Span) {
			defer wg.Done()
			defer func() { <-slots }()
			export(s)
		}(s)
	}
	wg.Wait()
}
```

## Walkthrough

- `TestWindowIsNeverExceeded` instruments `export` itself: it increments an in-flight counter on entry, records the high-water mark with a CAS loop, yields to give any other export a chance to overlap, and decrements on exit. With the release moved after the work, the peak is exactly the window. With the planted version, thousands of exports are inside the function at once and the peak blows past it immediately.
- The `window_1` row is the clearest statement: a window of one must fully serialise the exports, so any observed peak above 1 is proof the slot was released too early.
- `TestGoroutineCeilingAtScale` runs 100,000 spans with a window of 8 and samples `runtime.NumGoroutine()` from inside the exporter. Correct code holds a handful of goroutines; the planted code climbs towards the input size, which is exactly the resource ceiling staff-level work is graded on.
- `TestSlowConsumerHoldsSteady` makes the exporter deliberately slow (busy yielding, never sleeping, so the test stays deterministic) and checks the peak again. This is the backpressure property: while the window is full, `slots <- struct{}{}` blocks the producer loop, which in turn stops draining `in`, which pushes back on the upstream producer. Release early and that chain is broken at the first link.
- Every test also checks each span was exported exactly once and that goroutines return to baseline, so the fix cannot be "drop spans" or "leak workers".

## Pitfalls

- **Releasing at the top of the goroutine.** The planted defect: the semaphore then bounds goroutine *creation rate*, not concurrency.
- **Acquiring inside the goroutine** (`go func(){ slots <- struct{}{}; ... }`). The producer loop no longer blocks, so it spawns a goroutine per span; they queue on the acquire instead, and the goroutine ceiling is breached even though the export concurrency is right.
- **`defer` in the wrong function.** A `defer` inside `export` or inside the loop body releases at the wrong scope entirely.
- **Releasing without `defer`** as the last statement of the goroutine: correct until `export` panics, after which the slot is lost forever and the window shrinks to zero — a deadlock that only shows up in production.
- **`wg.Add(1)` inside the goroutine.** The counter can be observed at zero before the goroutine starts, so `wg.Wait()` returns while exports are still running.
- **Replacing the window with an unbounded worker pool** started before the loop. That is a fine design, but the tests grade goroutines against the *window*, and the fix must stay inside the markers.
- **Assuming a buffered channel is "already" backpressure.** A buffer bounds queued items, not concurrent work; only holding the slot across the work bounds concurrency.
