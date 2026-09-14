# An Interpolated Percentile That Leans High

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

Two monitoring systems compute p50 from the same latency samples and disagree by one sample's worth, every time, in the same direction. One of them is spreading the percentile across `n` gaps instead of the `n-1` gaps that actually exist between `n` sorted samples.

## Task

Fix the single planted bug in [quantileinterpbug.go](quantileinterpbug.go):

1. Find and fix the one bug so the zero-based position is `(n-1) * p/100`.
2. p0 must land on the first sample and p100 on the last.
3. Interior percentiles must blend the two neighbouring samples in the right proportion.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Interpolated([1 2 3 4], 50)
Output: 2.5
```

**Example 2:**

```
Input:  Interpolated([1 2 3 4], 25)
Output: 1.75
```

**Example 3:**

```
Input:  Interpolated([0..9], 90)
Output: 8.1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **n samples have n−1 gaps** | Interpolation walks the gaps, not the samples. |
| 2 | **The ends are the check** | Getting p0 and p100 exactly on real samples pins the formula down. |
| 3 | **A one-sample shift looks like noise** | Which is why two systems can disagree for years without anyone escalating. |

## Hint

Count the intervals between four sorted samples.

## Validate

```bash
make verify
```
