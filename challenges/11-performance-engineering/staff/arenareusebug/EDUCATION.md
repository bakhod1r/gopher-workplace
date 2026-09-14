# One Sample's Scratch Space Overwrites The Next One

## Intuition

A slice carved out of a larger array does not own only the bytes between its bounds. Its capacity runs to the end of the array, and `append` uses capacity, not length. So a region handed out as `buf[off:off+n]` can be grown straight over the next region — no copy, no reallocation, no error.

## Approach

1. Hand out the region with its capacity pinned to its length.
2. Then `append` past the end has nowhere to go in the block and must allocate a fresh array, leaving the neighbour untouched.

## Solution

```go
return a.buf[off : off+n : off+n]
```

## Walkthrough

The buggy line reads as the obvious way to slice a block, and every test that only writes within the region's length passes. The damage needs two things at once: a caller that appends, and a later `Alloc` that hands out the bytes just past it. `TestGrowingARegionLeavesItsNeighbourAlone` sets up exactly that pair and reads the neighbour back. `TestAllocDoesNotAllocate` pins the other half of the contract: the fix must not turn `Alloc` into a heap allocation.

## Pitfalls

- Copying the region out to a fresh slice to be safe, which defeats the point of the arena.
- Capping only some of the call sites: the bound belongs at the point the region is handed out, not at the point it is grown.
- Handing back a region after `Reset` — the block is reused and zeroed, so the reference is stale even though the memory is still valid.
