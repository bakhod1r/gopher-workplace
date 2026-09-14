# The Interpolated Quantile Leans The Wrong Way

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

With two samples, 0ms and 10ms, this quantile function claims the 25th percentile is 7.5ms. Quarter of the way up a range that spans 0 to 10 is 2.5. Whenever the requested position falls exactly on a sample the answer is right, which is why every test written against odd-length fixtures passed.

## Task

Fix the single planted bug in [quantileinterpbug.go](quantileinterpbug.go):

1. Find and fix the one bug so the interpolation weight points from the lower sample toward the upper one.
2. Positions that land exactly on a sample must still return that sample.
3. `q == 0` returns the minimum, `q == 1` the maximum, and the input must not be reordered.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Quantile([1 2 3 4], 0.5)
Output: 2.5
```

**Example 2:**

```
Input:  Quantile([0 10], 0.25)
Output: 2.5
```

**Example 3:**

```
Input:  Quantile([1 2 3], 0.5)
Output: 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Linear interpolation** | `lo + frac·(hi-lo)` — `frac` is the distance already travelled from `lo`. |
| 2 | **Complementing the weight** | `1-frac` measures the distance remaining, which mirrors the result about the midpoint. |
| 3 | **Symmetric cases hide it** | At `frac == 0.5` both forms agree, so a median-only test proves nothing. |

## Hint

Substitute `frac == 0` and check which sample comes back.

## Validate

```bash
make verify
```
