# The Merge That Forgets How Many

## Intuition

A centroid is a (value, count) pair. Merging by re-adding the value once turns "seven thousand requests took 20ms" into "one request took 20ms". The set of values survives, so the merged digest looks plausible — the minimum and maximum are right — but the distribution over those values has been flattened towards uniform, which pulls every upper quantile down.

## Approach

1. Each centroid `c` in the other digest already carries the number of samples it stands for in `c.Weight`.
2. `AddWeighted` exists precisely to fold that many samples in at once.
3. Pass `c.Weight` instead of the literal 1. Nothing else changes: `AddWeighted` already handles both the new-centroid and the existing-centroid case, and keeps `total` in step.

## Solution

```go
d.AddWeighted(c.Mean, c.Weight)
```

## Walkthrough

Take `a` holding value 10 with weight 3 and `b` holding value 20 with weight 7. `a.Merge(b)` with the bug adds 20 once, so `a` has centroids `{10:3, 20:1}` and a total of 4. `Quantile(0.9)` wants cumulative weight `int64(0.9*4) = 3`, which the first centroid already reaches, so it returns 10 — the p90 of a stream that is 70% twenties.

With `c.Weight`, `a` becomes `{10:3, 20:7}` with a total of 10. `Quantile(0.9)` wants 9, passes 3 at the first centroid and reaches 10 at the second, and returns 20. The scale test splits 100000 samples across two shards, merges, and requires the merged count and every quantile to equal the digest built from the whole stream; the buggy version loses 76 samples' worth of weight from every duplicated value and misses on the count alone.

## Pitfalls

- Averaging the two means when centroids collide (`(a+b)/2`) without touching the weights: the values move too, and an unweighted average of two clusters of unequal size is simply wrong.
- Adding `o.total` to `d.total` after the loop to fix the count: the count then agrees while the per-centroid weights, which is what `Quantile` actually walks, are still wrong.
- Calling `d.Add(c.Mean)` in a `for i := int64(0); i < c.Weight; i++` loop: correct, but it turns an O(centroids) merge into an O(samples) one, which is the cost the sketch existed to avoid.
