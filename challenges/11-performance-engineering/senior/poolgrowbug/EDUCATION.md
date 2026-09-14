# One Huge Request Pins Memory Forever

## Intuition

A pool's steady-state memory is the largest thing ever put into it, multiplied by how many entries it holds. Without a size check, a single outlier payload sets that high-water mark permanently: the oversized buffer is recycled, reused, and put back for as long as the process runs.

## Approach

1. Reject buffers whose capacity exceeds `MaxKeep`, before recording or pooling them.

## Solution

```go
if cap(*b) > MaxKeep {
	return
}
p.record()
p.pool.Put(b)
```

## Walkthrough

Appending a megabyte to a pooled buffer grows its backing array to a megabyte. `Get` resets the length to zero, so it *looks* small, but `cap` is unchanged and the memory is still held. The comparison must therefore be on `cap`, and it must be `>` rather than `>=` so a buffer sitting exactly at the limit — the common case once the pool has warmed up — is still recycled.

## Pitfalls

- Checking `len(*b)` instead of `cap(*b)`, which is always 0 at this point and never rejects anything.
- Pooling the slice rather than a pointer to it: `sync.Pool` boxes the interface value, allocating on every `Put`.
- Setting `MaxKeep` below the common request size, which turns every `Put` into a drop and every `Get` into an allocation.
