# A Fleet Profile That Shows One Machine

## Intuition

`out.Samples += p.Samples` accumulates and `out.Flat[fn] = v` overwrites. One line up, one line down, two completely different operations.

## Approach

1. Accumulate the per-function values the same way the sample count is accumulated.

## Solution

```go
out.Flat[fn] += v
```

## Walkthrough

With three profiles each reporting `hot: 100`, the merge returns `hot: 100` — whichever profile was iterated last wins. The sample count reports 3, so the result looks like a merge of three profiles in which two of them were idle.

## Pitfalls

- `=` where `+=` was meant, in any aggregation loop.
- Testing a merge with disjoint keys only, where assignment and addition agree.
- Trusting the sample count as evidence that the values merged correctly.
