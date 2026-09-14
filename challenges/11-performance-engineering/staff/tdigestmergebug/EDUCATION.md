# The Merged Latency Sketch Forgets Most Of Its Samples

## Intuition

A centroid is a pair: where the cluster sits and how many samples it stands for. Compression folds adjacent centroids to stay inside the bound, so the fold is the only place the sample count is carried forward. Dropping one side's weight there throws away half the samples on every pass, and compression runs on every add and every merge.

## Approach

1. Compute the combined weight once.
2. Use it both for the weighted mean and as the new centroid's weight.

## Solution

```go
func combine(a, b Centroid) Centroid {
	w := a.Weight + b.Weight
	return Centroid{Mean: (a.Mean*a.Weight + b.Mean*b.Weight) / w, Weight: w}
}
```

## Walkthrough

The buggy line already computes `w` and uses it in the mean, so the arithmetic that people check by hand is right — `combine({10,1},{20,3})` returns the correct mean of 17.5. Only the weight field is wrong, and nothing in the digest's shape reveals it: the centroid count stays bounded, the quantile walk still returns a value in range.

`TestAddKeepsEveryWeight` pins it directly — 500 samples report a total weight of 8, one per surviving centroid. `TestMergeKeepsEveryWeight` shows the same at merge time, and `TestQuantileTracksTheDistribution` shows the consequence: with the weights collapsed to the left-hand side of each fold, the cumulative walk crosses the target far too late and the median reads near the maximum.

`TestMergeStaysInsideTheBound` holds the other half of the contract, with a three-second guard: 2000 merges into a 32-centroid digest must neither exceed the bound nor slow down as the digest fills.

## Pitfalls

- Averaging the two means unweighted, which is correct only when both sides stand for the same number of samples — after the first fold they never do.
- Compressing with an `if` instead of a loop, so a merge that doubles the centroid count leaves the digest above its bound.
- Merging centroids that are not adjacent in sorted order, which produces a cluster whose mean lies outside the range it covers.
