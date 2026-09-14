# The Trimmed Mean Is Trimming Asymmetrically

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A trimmed mean is meant to drop the same amount from each tail so the centre it reports stays centred. This one reports a mean that is consistently below the untrimmed median, and running it with 0% still loses the slowest sample. More is being cut from the top than from the bottom.

## Task

Fix the single planted bug in [outliertrimbug.go](outliertrimbug.go):

1. Find and fix the one bug so exactly `floor(n * pct / 100)` samples are removed from each end.
2. `pct == 0` must return every sample, sorted.
3. The input slice must not be reordered.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Trim([1 2 3 4 5 6 7 8 9 10], 10)
Output: [2 3 4 5 6 7 8 9]
```

**Example 2:**

```
Input:  Trim([3 1 2], 0)
Output: [1 2 3]
```

**Example 3:**

```
Input:  Trim([1 2 3 4], 10)
Output: [1 2 3 4]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Half-open slice bounds** | `s[lo:hi]` excludes `hi`; subtracting one more drops a real element. |
| 2 | **Symmetry is the point** | A trimmed mean is only unbiased if both tails lose the same count. |
| 3 | **Test the identity case** | `pct == 0` must be a no-op; an off-by-one shows up there immediately. |

## Hint

Write out the indices for `n == 10, lo == 1` and count how many survive.

## Validate

```bash
make verify
```
