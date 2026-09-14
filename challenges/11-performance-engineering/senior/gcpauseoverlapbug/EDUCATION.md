# Ninety Seconds Of Pause Per Minute

## Intuition

Two overlapping pauses do not stop the world twice over the shared region. The total is the measure of the *union* of the intervals, so each new interval may only add the part of itself that lies beyond everything already counted.

## Approach

1. Start each interval at the later of its own start and the sweep cursor.

## Solution

```go
start = max(p.StartNS, cursor)
```

## Walkthrough

Sorted by start, `{0,10}` sets `cursor` to 10 and adds 10. `{5,20}` overlaps: only `[10,20)` is new. The planted version starts at 5 and adds 15, giving 25 for what is really 20ns of stopped world. Clamping to the cursor adds exactly 10. The fully nested case is already handled by the `p.EndNS <= cursor` guard above, which skips intervals that add nothing at all.

## Pitfalls

- Deduplicating identical intervals and calling it done; partial overlaps are the common case.
- Sweeping without sorting first, where the cursor jumps backwards and the clamp stops meaning anything.
- Using `Longest` as a proxy for the total — a hundred short pauses hurt more than one long one, and neither number substitutes for the other.
