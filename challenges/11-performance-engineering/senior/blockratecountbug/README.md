# The Block Profile Under-reports By Exactly The Sample Rate

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Block profiling is enabled with a rate of 100 — one blocking event in a hundred is recorded. The contention report says a call site blocked three times during a run where it was known to block hundreds. Raising the rate to 1000 makes the reported numbers go *down*, which is the tell: the report is quoting sample counts and calling them event counts.

## Task

Fix the single planted bug in [blockratecountbug.go](blockratecountbug.go):

1. Find and fix the one bug so each site's estimate scales the sample count by `rate`.
2. A rate of 1 must report the sample count unchanged.
3. Repeated entries for one site must still accumulate, and the `rate <= 0` behaviour must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Estimate([{a 3 0}], 100)
Output: map[a:300]
```

**Example 2:**

```
Input:  Estimate([{a 2 0} {b 5 0}], 10)
Output: map[a:20 b:50]
```

**Example 3:**

```
Input:  Estimate([{a 7 0}], 1)
Output: map[a:7]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sampling profilers estimate** | A sample is evidence of `rate` events, not of one. |
| 2 | **`runtime.SetBlockProfileRate`** | The argument is a sampling period; changing it changes the scale of every raw count. |
| 3 | **The direction test** | If raising the rate lowers your numbers, you are reporting samples, not estimates. |

## Hint

`rate` is checked at the top and then never used again.

## Validate

```bash
make verify
```
