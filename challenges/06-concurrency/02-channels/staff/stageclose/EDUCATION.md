# Stage Close

## Intuition

`for v := range in` ends when the upstream closes. At that instant the stage still holds state: a partially filled batch that will never reach `size`, because there is no more input. The planted code goes straight from the end of the loop to the deferred `close(out)`, and those records are dropped.

There is no error, no panic, no goroutine leak. The pipeline simply writes fewer records than it read — up to `size-1` per file, which is small enough to look like noise and constant enough to corrupt every downstream aggregate.

The rule generalises: any stage that accumulates has to flush what it holds when its input ends. Close is the end of the *stream*, not permission to discard the buffer.

## Approach

1. After the range loop, check whether anything is still buffered.
2. If so, send it downstream.
3. Guard with `len(batch) > 0` so an empty input does not emit a zero-length batch.

## Solution

```go
batch := make(Batch, 0, size)
for v := range in {
	batch = append(batch, v)
	if len(batch) == size {
		out <- batch
		batch = make(Batch, 0, size)
	}
}
if len(batch) > 0 {
	out <- batch
}
```

## Walkthrough

- `exact_fit` and `size_one` pass with the bug — inputs that divide evenly leave nothing buffered, which is exactly why this defect survives testing.
- `one_short` and `partial_only` are the discriminators; `partial_only` is the extreme case where *all* the data is lost.
- `empty` guards the fix: flushing unconditionally would emit a spurious empty batch, and the test asserts batch sizes are `1..size`.
- The 200_003-record test pins the exact tail: batch count and the size of the last batch, so an off-by-one in the flush is caught too.
- Allocating a fresh `batch` after each send matters: reusing the slice with `batch = batch[:0]` would hand the downstream stage a slice whose backing array the stage keeps overwriting.

## Pitfalls

- Ending a stage without flushing accumulated state — the defect here.
- Flushing without the `len > 0` guard: empty batches downstream, and an empty file that produces one batch.
- `batch = batch[:0]` after sending: the receiver and the sender then share a backing array, and the next records overwrite the batch already in flight.
- Closing `out` inside the loop instead of deferring it — a `send on closed channel` panic on the next batch.
