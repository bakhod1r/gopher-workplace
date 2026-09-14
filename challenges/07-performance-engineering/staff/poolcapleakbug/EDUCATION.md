# The Pool That Keeps Every Size It Has Ever Seen

## Intuition

`Put` is the admission control point of a pool, and this one admits everything. Two separate budgets are therefore unenforced. The item count grows without limit, so the free list itself becomes a large slice. Worse, capacity grows without limit: a buffer handed back with `len` 0 still owns its whole backing array, so one megabyte-sized export buffer pins a megabyte in the pool for the life of the process. A mixed-size workload accumulates one of everything it has ever seen.

The fix is a two-clause guard before the append, using the limits the pool already stores.

## Approach

1. Reject a buffer whose capacity exceeds `p.maxCap`.
2. Reject a buffer arriving when the pool already holds `p.maxItems`.
3. Count both rejections in `p.dropped` and return without retaining anything.

## Solution

```go
if cap(b) > p.maxCap || len(p.free) >= p.maxItems {
	p.dropped++
	return
}
p.free = append(p.free, b[:0])
p.kept++
```

## Walkthrough

`TestRetainedCapacityStaysBoundedUnderMixedSizes` runs 100000 get/put cycles over the sizes 16, 256, 1024, 65536, 64, 262144 and 4096 against a pool configured for 8 items of at most 4096 bytes. With the bug the free list reaches tens of thousands of entries and `Retained` runs into the hundreds of megabytes, dominated by the 65536- and 262144-byte buffers that keep coming back. With the guard, the two oversized classes are dropped on the way in, the list never exceeds 8 entries, and `Retained` stays at or below 32768 bytes while `Dropped` climbs — which is exactly the intended behaviour, since the oversized callers simply allocate fresh each time.

## Pitfalls

- Testing `len(b) > p.maxCap` : a buffer is normally returned with length 0, so this admits every oversized allocation.
- Trimming with `b = b[:p.maxCap]` before retaining: re-slicing does not shrink the backing array, so the capacity is still pinned.
- Evicting the oldest entry instead of dropping the new one: the count is then bounded but a single oversized buffer still displaces a useful one, and the capacity bound is still unenforced.
