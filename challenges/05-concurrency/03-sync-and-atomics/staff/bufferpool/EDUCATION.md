# Pooled Log Frame Encoder

## Intuition

`sync.Pool.Put` is a handover, not a hint. From that instant the buffer belongs to the pool and may be given to another goroutine on another core. Returning a slice that points into it hands the caller a view of memory that somebody else is about to overwrite — the pooling equivalent of returning a pointer to a freed object.

## Approach

1. Recognise that the returned frame must outlive the call, and the scratch buffer must not.
2. Copy the framed bytes into a fresh slice the caller owns.
3. Only then return the scratch buffer to the pool.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	frame := make([]byte, len(*buf))
	copy(frame, *buf)
	e.pool.Put(buf)

	return frame
	// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

In the buggy version, `Encode("alpha")` renders `<alpha>`, hands the buffer back, and returns a slice into it. The very next `Encode` on the same P gets that identical buffer from the pool, truncates it, and writes `<bravo-0>` — and the caller's `first` slice, which it has been holding all along, now reads `<bravo-0>`. Under the pressure test the same thing happens across cores, so a frame can be rewritten by an unrelated goroutine while it is being shipped. Copying first keeps the pooled buffer as pure scratch: one allocation per call for the frame, and the 256-byte scratch space is still recycled.

## Pitfalls

- Deferring the `Put` and still returning `*buf`: the handover just happens slightly later, and the aliasing is unchanged.
- Returning `append([]byte(nil), *buf...)` — the same fix, and worth knowing it allocates exactly once.
- Putting back a buffer that has grown enormous: pools keep the capacity, so very large scratch buffers should be dropped instead of pooled.
- Concluding that pooling is the problem; the problem is returning a reference to something you gave away.
