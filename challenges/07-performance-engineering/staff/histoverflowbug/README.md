# The Bucket That Ran Out Of Room

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The latency histogram is replicated per route and per pod, so the tally type was chosen to keep the whole metric set small. In staging, where the load generator sends a few thousand requests, the numbers match the access log exactly. In production the p50 bucket reports a request rate that resets to nothing several times a minute, and merging the per-pod histograms makes it worse rather than better.

## Task

Fix the single planted bug in [histoverflowbug.go](histoverflowbug.go):

1. A bucket must hold every sample that lands in it, at production volume.
2. `Total` must never go backwards as samples arrive.
3. Merging eight pods of 50000 samples each must report 400000.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  1000 samples of 5 into New([10, 100]); Count(0)
Output: 1000
```

**Example 2:**

```
Input:  200000 samples of 5 into New([10, 100]); Count(0)
Output: 200000
```

**Example 3:**

```
Input:  merge 8 histograms of 50000 samples each; Total()
Output: 400000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unsigned wraparound** | Go's fixed-width integers wrap silently; there is no panic and no flag to check. |
| 2 | **Sizing a counter for its lifetime** | The bound is the largest value the counter can reach before it is reset, not the typical one. |
| 3 | **Monotonicity as a test** | A counter that must never decrease is a cheap, deterministic assertion that catches every wrap. |

## Hint

Work out the largest number a bucket can hold today, then compare it with a minute of production traffic.

## Validate

```bash
make verify
```
