# The Bucket That Ran Out Of Room

## Intuition

`count` is an alias for `uint16`, so a bucket can hold 65535 samples and no more. Sample 65536 wraps it to 0. Nothing panics, nothing logs, and the arithmetic everywhere else — `Count`, `Total`, `Merge` — is already done in `uint64`, so it faithfully reports the wrapped value as if it were real. The type is the entire bug.

## Approach

1. Work out the largest value a bucket must reach: every request that lands in it between resets, across every merged replica.
2. Widen the alias to a type that covers it. `uint64` costs 8 bytes per bucket and removes the question permanently.
3. Nothing else changes: `Count`, `Total` and `Merge` already widen to `uint64`.

## Solution

```go
type count = uint64
```

## Walkthrough

`TestSmallVolume` sends 1000 samples into bucket 0 and reads back 1000 — well inside 65535, which is exactly why staging looked healthy.

`TestProductionVolumeInOneBucket` sends 200000. The tally reaches 65535, wraps to 0, and keeps going; at the end it holds 200000 mod 65536 = 3392. `Count(0)` reports 3392 and `Total` agrees with it, so there is no internal inconsistency to notice.

`TestTotalIsMonotonic` pins down the moment it happens: `Total` climbs to 65535 and the next `Observe` drops it to 0, so the monotonicity check fires at sample 65536.

`TestMergeAccumulatesAcrossPods` shows why merging made it worse. Each of the eight pods records 50000 samples, which fits. `Merge` then adds them into one bucket, and the destination wraps on the second pod; the final total comes back as 400000 mod 65536 = 6784 instead of 400000.

## Pitfalls

- Saturating at the maximum instead of widening: a bucket stuck at 65535 stops lying about the direction of the trend but still reports the wrong rate, and the merged total is still wrong.
- Moving to `uint32` because "no bucket sees four billion requests": it survives a scrape interval and then fails on a long-running counter or a wide fan-in merge, which is the same bug with a longer fuse.
- Widening `Count` and `Total`'s return types instead: they are already `uint64`; the value they are handed has wrapped before they see it.
