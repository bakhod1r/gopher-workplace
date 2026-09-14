# A Trim That Only Cuts One End

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The trimmed mean was added to stop one wild benchmark run from moving the numbers. It works — and every result since has been slightly lower than the untrimmed mean, even on clean data. The trim is removing the slow tail and leaving the fast one.

## Task

Fix the single planted bug in [outliertrimbug.go](outliertrimbug.go):

1. Find and fix the one bug so `k` samples are discarded from *each* end.
2. Trimming symmetric data must not move the mean.
3. The clamping, sorting-a-copy and empty-input behaviour must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  TrimmedMean([1 2 3 4 100], 20)
Output: 3
```

**Example 2:**

```
Input:  TrimmedMean([-100 -1 0 1 100], 20)
Output: 0
```

**Example 3:**

```
Input:  TrimmedMean([0 10 10 10 1000], 20)
Output: 10
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Symmetric trimming is unbiased** | Cutting one end shifts the estimate every single time. |
| 2 | **The window is `s[k : len(s)-k]`** | Two bounds, not one, and both use the same `k`. |
| 3 | **Symmetric data is the test** | If the trimmed mean of symmetric samples moves, the trim is lopsided. |

## Hint

The slice expression has a `k` at one end only.

## Validate

```bash
make verify
```
