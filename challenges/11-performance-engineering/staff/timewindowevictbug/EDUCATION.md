# The One-Second Rate Window Is Always Empty

## Intuition

`expired` and "inside the window" are complements. `now - ts < width` is the membership test; using it as the expiry test inverts the window, so the front of the queue is dropped while it is still fresh and anything genuinely old stops the eviction loop on its first iteration.

## Approach

1. State the membership rule: a sample is inside while `now - ts < width`.
2. Make `expired` its negation.

## Solution

```go
func (w *Window) expired(ts, now int64) bool {
	return now-ts >= w.width
}
```

## Walkthrough

The buggy expression is the one that appears in every description of the window, which is what makes it easy to write in the wrong place. It also fails in a way that looks like a data problem rather than a logic one: the window is not corrupt, it is empty, and the samples it does hold arrived at the edge.

`TestSamplesInsideTheWindowAreKept` pins the direction — three samples well inside a 1000 ms window must all survive. `TestSampleExactlyOneWidthOldIsEvicted` pins the boundary, which is the half of the fix a plain negation still has to get right. `TestWindowStaysBoundedOverALongStream` is the standing ceiling: 200,000 samples one millisecond apart through a 1000 ms window must never leave more than 1000 entries, with a three-second guard so a window that stops evicting fails quickly instead of consuming the machine.

## Pitfalls

- Evicting with `>` rather than `>=`, which keeps one stale sample per timestamp forever at a steady arrival rate.
- Comparing against the wall clock instead of the newest timestamp seen, which makes replayed or backfilled data evict itself on arrival.
- Reslicing with `w.samples = w.samples[i:]` and never copying down, so the backing array keeps growing even though the length is bounded.
