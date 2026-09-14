# The Median Of An Even Sample Set Is Biased High

## Intuition

`sorted[n/2]` is correct only for odd `n`. For even `n` it is the upper of the two middle samples, so the reported median is always the larger side of the true centre.

## Approach

1. Branch on parity.
2. For even `n`, average `sorted[n/2-1]` and `sorted[n/2]`.

## Solution

```go
if n%2 == 1 {
	return sorted[n/2]
}
return (sorted[n/2-1] + sorted[n/2]) / 2
```

## Walkthrough

For `[1 2 3 4]`, `n/2` is 2 and the buggy code returns 3. The two middle samples are `sorted[1] == 2` and `sorted[2] == 3`, so the median is 2.5. With `[10 20]` the bias is at its most visible: the code returns 20, the whole upper half of the data. Odd counts are unaffected, which is why the discrepancy only shows up in some runs.

## Pitfalls

- Writing `(sorted[n/2] + sorted[n/2+1]) / 2`, which reads past the end when `n == 2`.
- Summing then dividing in integer arithmetic, which truncates the `.5` straight back out.
- Sorting the caller's slice in place.
