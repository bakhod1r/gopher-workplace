# The Last Few Bytes Of Every Capture Arrive As Zeroes

## Intuition

`off+chunk <= len(src)` is the condition for a *full* chunk being available, not for work remaining. When fewer than `chunk` bytes are left, the loop stops and those bytes are never copied. The destination was allocated at full length and zeroed, so the missing tail reads as zeroes rather than as a short buffer — there is nothing to notice at the call site.

## Approach

1. Loop while there are bytes left, not while a full chunk is left.
2. Clamp the chunk end to the buffer length so the final, short chunk slices in range.

## Solution

```go
for off := 0; off < len(src); off += chunk {
	end := off + chunk
	if end > len(src) {
		end = len(src)
	}
	copy(dst[off:end], src[off:end])
}
```

## Walkthrough

The two halves of the fix have to arrive together: changing the loop bound alone makes the last `src[off:end]` slice past the end and panic, which is why the clamp is not optional. The buggy version passes `TestDrainExactMultipleOfTheChunk` and every other input whose length divides by the chunk. `TestDrainChunkLargerThanTheBuffer` is the extreme case — the loop body never runs at all and the whole buffer is lost.

## Pitfalls

- Fixing the loop bound and forgetting the clamp, trading silent truncation for an index panic on exactly the inputs that were broken.
- Handling the remainder in a separate block after the loop, which works but duplicates the copy and drifts when the chunk logic changes.
- Relying on `copy` returning the smaller length: it does, but only after the slice expression that produced the out-of-range bound has already panicked.
