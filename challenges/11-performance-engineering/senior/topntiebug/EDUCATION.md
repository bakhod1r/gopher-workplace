# The Top-10 Table That Changes Between Runs

## Intuition

The value comparison is descending on purpose: hottest first. The tie break was written next to it and picked up the same reversed argument order, so names descend too.

## Approach

1. Keep `cmp.Compare(b.Value, a.Value)` — descending by value is wanted.
2. Compare names ascending: `cmp.Compare(a.Name, b.Name)`.

## Solution

```go
return cmp.Compare(a.Name, b.Name)
```

## Walkthrough

For `{zeta 5}` and `{alpha 5}` the values tie, so the second clause decides. `cmp.Compare("alpha", "zeta")` is negative, putting `alpha` first. With the bug it returned positive and `zeta` won. At `n == 1` that is not a cosmetic difference: the wrong symbol is the one that gets reported as hot.

## Pitfalls

- Sorting by value alone and relying on `slices.SortFunc`, which is not stable — equal rows may come out in any order.
- Copying the descending comparator to a field where ascending is meant.
- Sorting the caller's slice in place, so the profile is reordered as a side effect of rendering it.
