# The Merged Profile Blames Whichever Machine Was Sampled Fastest

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Captures from the whole fleet are merged into one profile before anyone looks at it. A handful of hosts run the profiler at 1000 Hz because they were being investigated last month; the rest run at 100 Hz. The merged flame graph is dominated by the stacks from those few hosts, and each round of "optimise the top of the profile" makes no difference to the fleet's CPU.

## Task

Fix the single planted bug in [mergesamplescalebug.go](mergesamplescalebug.go):

1. Find and fix the one bug so merged values are nanoseconds of CPU time, not raw sample counts.
2. Two captures that observed the same CPU time must contribute the same value regardless of the rate they were sampled at.
3. The merge stays a single pass over the samples.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  [{period 10ms, {a:3}}]
Output: {a: 30000000}
```

**Example 2:**

```
Input:  [{period 10ms, {a:3}} {period 1ms, {a:5}}]
Output: {a: 35000000}
```

**Example 3:**

```
Input:  [{period 10ms, {slow:100}} {period 1ms, {fast:1000}}]
Output: {slow: 1000000000, fast: 1000000000}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sample counts are not measurements** | A count is a measurement only once multiplied by what one sample represents. |
| 2 | **Normalise before combining** | Values from different captures live in different units until they are converted to a common one. |
| 3 | **Rate bias** | Merging raw counts weights each capture by its sampling rate, which is a property of the operator, not of the workload. |

## Hint

What does `Profile.PeriodNanos` exist for?

## Validate

```bash
make verify
```
