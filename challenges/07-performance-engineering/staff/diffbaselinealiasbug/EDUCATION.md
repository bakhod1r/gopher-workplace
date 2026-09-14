# The Baseline That Moved Under The Comparison

## Intuition

A map value in Go is a header pointing at shared buckets. `out := baseline` does not copy anything the writes will touch — `out` and `baseline` are two names for one table. Every `out[fn] = ...` overwrites the baseline in place, so the first diff is right and the baseline is destroyed on the way out.

## Approach

1. Allocate a fresh map for the result, sized for the current profile.
2. Write only into that fresh map; keep reading the untouched baseline.
3. The rest of the function is already correct once the aliasing is gone.

## Solution

```go
out := make(Profile, len(current))
```

## Walkthrough

Start with `baseline = {"parse":100, "encode":100}`. The first candidate is `{"parse":200, "encode":100}`. The loop computes `out["parse"] = 200 - 100 = 30`... but `out` *is* `baseline`, so `baseline["parse"]` becomes 100 and `baseline["encode"]` becomes 0. The returned report is correct: `parse` regressed by 100.

The second candidate is `{"parse":100, "encode":300}`. Now the baseline reads `{"parse":100, "encode":0}`, so the diff reports `encode` up by 300 rather than 200, and `parse` unchanged rather than back to normal — a report the bot cannot explain. In the scale test this is even blunter: `TotalDelta` is `len(current)` in round 0 and something else in round 1, because each round's deltas became the next round's baseline.

## Pitfalls

- `out := Profile{}` with no size hint works, but growing a 50000-entry map from nothing is the avoidable cost this code was measuring in the first place; size it.
- Copying the baseline into `out` first and then subtracting in place: correct, but it makes the result carry every baseline key with a stale value if the loop is ever changed, and it copies twice the data for no benefit.
- Making the caller pass a copy of the baseline: that pushes the invariant onto every call site and the bot's whole point is that the baseline is loaded once and reused.
