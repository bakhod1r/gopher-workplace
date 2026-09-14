# The Pool That Only Grows

## Intuition

A free list keeps whatever you hand it. Hand it one buffer that grew to a megabyte and the pool now owns a megabyte for the rest of the process — the memory is not garbage, it is *reachable*, so the collector cannot help.

## Approach

1. Compare `cap(b)` against the retention limit and only append when it fits.

## Solution

```go
if cap(b) <= MaxRetainedCap {
	p.free = append(p.free, b[:0])
}
```

## Walkthrough

`Handle(p, 1<<20)` grows the pooled buffer to a megabyte of capacity and puts it back. Every later 32-byte render takes that buffer, uses 32 bytes of it, and puts it back — so `RetainedBytes` stays at a megabyte forever. Checking `cap` drops the spike buffer once, the next `Get` allocates a fresh 64-byte one, and the steady state stays small.

## Pitfalls

- Checking `len(b)` instead of `cap(b)`: the buffer is reset to length zero before `Put`, so the check always passes.
- Setting the limit from the *average* size; it should sit above the common case so normal traffic still recycles.
- Assuming `sync.Pool` handles this for you — it drops entries on GC, but a hot pool refills with the same oversized buffers.
