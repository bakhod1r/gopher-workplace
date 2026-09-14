# The Merged Sketch Reports Fewer Samples Than One Shard Counted

## Intuition

A count-min cell is a sum of observations: every key hashing to it adds to the same counter. `Estimate` takes the minimum across the rows because collisions can only push a cell up, so the smallest row is the tightest upper bound. That argument holds only if every observation is in the table exactly once. A cell-wise `max` merge keeps one shard's contribution and throws the other away, so the table now holds fewer observations than the stream contained and the "upper bound" is below the truth.

## Approach

1. Merge the tables the way the counters were built: add them.
2. Leave `Estimate` alone — the row minimum is still the right read once the table is a real sum.

## Solution

```go
s.table[i][j] += o.table[i][j]
```

Cell-wise addition is what makes the structure mergeable: the sketch of the concatenated stream is the sum of the sketches, for the same reason the counters themselves are sums.

## Walkthrough

`max` survives the obvious tests. With disjoint keys, one side of every cell is zero, so max and sum agree — `TestMergeOfDisjointKeysKeepsBoth` passes in both states. It only diverges when both shards saw the same key, which is exactly the case that matters: the hot symbols. `TestMergeAddsTheCountsOfBothSketches` pins it with two shards of five, and `TestMergedShardsMatchDirectCounting` pins it across four shards of twenty thousand keys.

## Pitfalls

- `max` merges are correct for a different structure — an HLL register, or a max-gauge — and the habit transfers silently into a summing one.
- Adding `uint32` counters that can saturate: at fleet scale the cells need to be wide enough, or the overflow reintroduces an undercount.
- Merging sketches with different hash seeds or widths. The cells then do not correspond and the sum is meaningless, which is why the width check comes first.
