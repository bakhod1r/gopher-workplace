# Trace Span Shipper

## Intuition

Batching has two triggers, not one: the batch filled up, or the input ended. The loop handles the first. The second happens exactly once, right after `range` returns — and code that is missing there loses data quietly, because an ended stream looks like a successful run.

## Approach

1. Note the only ship site is inside the loop, guarded by `len(batch) == size`.
2. After the loop, `batch` may hold between 1 and `size-1` spans.
3. Ship it when it is non-empty, before returning.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	if len(batch) > 0 {
		shipped = append(shipped, batch)
	}
	// CHANGE CODE ABOVE THIS LINE

	return shipped
```

## Walkthrough

Spans `s1,s2,s3` with size 2: `s1,s2` fill a batch and are shipped, `s3` goes into a fresh batch, and then the tracer closes the stream. The buggy version returns `[[s1 s2]]` and `s3` is dropped on the floor — no error, no warning, just a trace that ends early. With the guarded flush the result is `[[s1 s2] [s3]]`, and a stream that ends exactly on a boundary still ships nothing extra because `len(batch)` is zero.

## Pitfalls

- Flushing unconditionally: every stream that divides evenly now ships an empty batch to the collector.
- `batch = batch[:0]` instead of `batch = nil`: the shipped batch and the next one share an array, so an already-shipped batch mutates.
- Draining with a counted loop instead of `range`, which needs the span count in advance — the shutdown case is precisely when you do not have it.
- Flushing inside the loop on `len(batch) > 0`, which ships one span at a time and defeats the batching.
