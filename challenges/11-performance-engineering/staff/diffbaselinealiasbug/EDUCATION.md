# The Second Comparison Against The Baseline Shows No Regressions

## Intuition

`delta := base` does not copy anything. A map value is a pointer to the hash table, so `delta` and `base` are one table under two names. Every write in the two loops below lands in the caller's baseline: first each entry is negated, then the later capture is added on top. The returned numbers happen to be right, and the baseline is gone.

## Approach

1. Give the diff its own map, sized for the union of both inputs.
2. Leave the two loops alone — they are already correct once they write somewhere else.

## Solution

```go
delta := make(map[string]int64, len(base)+len(after))
```

## Walkthrough

The first diff of a run is correct, which is what makes this survive review and the first round of testing. The damage is only visible on the second use of the same baseline, or to whoever reads the baseline afterwards — and by then the values look like a capture, not like corruption.

`TestDiffLeavesBaselineIntact` checks the baseline directly. `TestDiffAgainstTheSameBaselineTwice` reproduces the gate's actual failure. `TestDiffRepeatsAtScaleWithoutDriftingTheBaseline` runs the same sequence over 200,000 symbols under a timeout, so a fix that copies the baseline entry by entry inside the inner loop is caught as well.

## Pitfalls

- Copying the baseline into the diff and then forgetting the symbols that exist only in the later capture.
- `maps.Clone` on a nil map returns nil, so a clone-based fix still panics on the first write for an empty baseline.
- A shallow copy when the values are themselves slices or maps: the top level is then private and everything under it is still shared.
