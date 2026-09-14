# Exported Histograms Keep Changing After They Were Taken

## Intuition

`h.buckets[:len(h.buckets):len(h.buckets)]` produces a new slice header with the same pointer. Bounding the capacity changes what a future `append` does; it changes nothing about the 4096 `int64` values both headers address. The snapshot and the live histogram are the same storage under two names.

## Approach

1. Allocate a bucket table of the same length.
2. Copy the counts into it.
3. Wrap that table, not the original one.

## Solution

```go
cp := make([]int64, len(h.buckets))
copy(cp, h.buckets)
return &Histogram{buckets: cp}
```

One allocation for the table plus one for the struct, independent of bucket count.

## Walkthrough

The three-index slice expression is what makes the buggy line look deliberate: it is the idiom for handing out a slice that cannot grow into the owner's storage, so it reads like defensive code. It defends against exactly one thing — `append` — and the collector never appends, it writes into existing buckets.

`TestSnapshotHoldsCountsAtTimeOfCall` pins the direction that matters in production: an `Observe` after the snapshot must not be visible through it. `TestWritingSnapshotLeavesOriginalAlone` pins the other direction, which is how a merging exporter corrupts the live table. `TestSnapshotAllocatesOncePerTable` keeps the fix from becoming a per-bucket loop of boxed values.

## Pitfalls

- `copy(cp, h.buckets)` into a `cp` declared with `var cp []int64` — `copy` writes `min(len)` elements, so a nil destination silently copies nothing.
- Snapshotting a struct with a slice field by value: the struct copies, the array behind the slice does not.
- Doing the copy correctly for `[]int64` and then shipping the same bug for a `map` field, where assignment aliases as well.
