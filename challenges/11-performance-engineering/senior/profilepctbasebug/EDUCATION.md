# Every Profile Says The Top Rows Are 100% Of The Time

## Intuition

Two things happen in the wrong order: the list is truncated for display, and then the denominator is computed from what is left. The base therefore describes the table rather than the profile, and the shares are renormalised to 100% by construction.

## Approach

1. Sum every entry, not just the ones that survived the cut.

## Solution

```go
for _, e := range sorted {
	base += e.Value
}
```

Summing `entries` directly is equally correct — the sort is a permutation, so the total is the same.

## Walkthrough

In example 2 the profile totals 10 and `c` is cut off. The correct base stays 10, so `a` is 50.0% and the two shown rows sum to 80% — the missing 20% is the tail, which is exactly the information the reader wants. With the bug the base is 8, `a` becomes 62.5%, and the tail vanishes from the picture.

## Pitfalls

- Computing anything numeric from the already-paginated or already-filtered view.
- Dropping the zero-base guard: with an all-zero profile the division yields `NaN` and the report prints `NaN%`.
- Assuming the shares should sum to 100%; when a table is truncated they should not, and forcing it hides the tail.
