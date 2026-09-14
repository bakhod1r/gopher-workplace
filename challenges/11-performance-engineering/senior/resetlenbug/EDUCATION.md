# The Reused Log Buffer Keeps Growing

## Intuition

Resetting a slice for reuse means setting its length to zero while keeping its backing array. `buf[:len(buf)]` reslices to the length it already had — a statement that does nothing at all — so every call appends to the previous contents.

## Approach

1. Reslice to zero length.

## Solution

```go
buf = buf[:0]
```

## Walkthrough

After the first call `buf` holds `"GET 200\n"` with length 8. The second call should overwrite from index 0; instead it appends, producing `"GET 200\nPOST 404\n"`. Over thousands of requests the length grows without bound, `append` reallocates repeatedly, and the "zero allocation" hot path becomes the biggest allocator in the profile. The capacity test is the one that pins the fix down: `buf[:0]` keeps the same backing array, so `&buf[0]` is unchanged.

## Pitfalls

- `buf = nil` also "resets" it, and throws away the capacity you were trying to reuse.
- Keeping the returned slice but forgetting that a growing append may have moved the array — always reassign from the return value.
- Reusing one buffer across goroutines; the reset makes the aliasing bug louder, not safer.
