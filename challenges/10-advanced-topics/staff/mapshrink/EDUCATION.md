# The Map Gave Back Its Entries But Not Its Memory

## Intuition

`len(s.m) == -1` is never true: a length is never negative. The rebuild path is dead code, so the map keeps the buckets it grew during the burst forever. The condition that was meant to be there compares the live set against the high-water mark.

## Approach

1. Rebuild when the live entries have fallen below `peak/threshold`.

## Solution

```go
if s.peak >= s.threshold && len(s.m) < s.peak/s.threshold {
	s.rebuild()
}
```

## Walkthrough

`rebuild` copies the survivors into a map sized for them and resets `peak` to the new length, so the next rebuild only happens after the live set has shrunk by the same factor again. That is what keeps the total work amortised: each rebuild costs O(live) and can only be triggered after the live set has fallen fourfold, so 200,000 deletes cause a handful of rebuilds, not one per delete — which is what the `Rebuilds() <= 20` assertion pins down.

The `s.peak >= s.threshold` guard matters for small maps: without it, a store holding three entries divides by four, gets zero, and can never trigger — harmless — while a store holding five rebuilds after a single delete, which is pure waste.

The busy-map test is the counterweight to the dial. Deleting a tenth of the entries leaves the map well populated; rebuilding there would copy 90 entries to save nothing.

## Pitfalls

- Rebuilding on an absolute count, which either never fires for a large map or thrashes for a small one.
- Forgetting to reset the peak after the rebuild, so the next delete rebuilds again immediately.
- Assuming `clear(m)` releases the buckets; it removes the entries and keeps the memory, which is the right choice for a map that refills and the wrong one after a burst.
