# The Block Profile That Wraps Around

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The internal tool that summarises block-profile fixtures reports total time spent blocked per site. On developer laptops, with a few hundred samples, the numbers match what the raw profile says. Against a production capture the total comes back small — sometimes negative — and the reported worst site moves around between captures.

## Task

Fix the single planted bug in [blockprofscalebug.go](blockprofscalebug.go):

1. Make `TotalDelay` accumulate in full 64-bit precision.
2. The result must be exact for a single site blocking for a trillion nanoseconds and for 100000 samples that add up past 2^31.
3. Adding more samples must never make the total go down.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  TotalDelay([]Sample{{"a", 2, 100}, {"b", 1, 5}})
Output: 205
```

**Example 2:**

```
Input:  TotalDelay([]Sample{{"a", 1000000, 1000000}})
Output: 1000000000000
```

**Example 3:**

```
Input:  TotalDelay(100000 samples of {Count: 3, Nanos: 250000})
Output: 75000000000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Integer width in accumulators** | A running total needs the width of the total, not the width of one term. |
| 2 | **Silent wraparound** | Go's integer conversions truncate without complaint; nothing reports the overflow. |
| 3 | **Scale tests** | Correct at n=10 and wrong at n=100000 is the signature of a width bug. |

## Hint

Ask what the accumulator can hold, not what each sample can hold.

## Validate

```bash
make verify
```
