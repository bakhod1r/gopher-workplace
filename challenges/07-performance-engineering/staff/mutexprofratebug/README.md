# The Mutex Profile That Half-Scales

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

Contention reports are built from mutex profiles collected at a sampling rate of one event in a thousand, so every number in a record has to be scaled back up before it means anything. The contention counts in the fleet report look plausible; the blocked time does not. Every site appears to block for a fraction of a nanosecond per event, and the numbers change when the sampling rate is retuned.

## Task

Fix the single planted bug in [mutexprofratebug.go](mutexprofratebug.go):

1. Find and fix the one bug so `Aggregate` returns full-population estimates for both fields of the summary.
2. A profile collected at rate 1 must be unchanged by aggregation.
3. `AvgCyclesPerContention` must come out the same whatever rate the profile was collected at.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Aggregate([{a 10 500}], 1)
Output: Summary{Contentions: 10, Cycles: 500}
```

**Example 2:**

```
Input:  Aggregate([{a 10 500}], 100)
Output: Summary{Contentions: 1000, Cycles: 50000}
```

**Example 3:**

```
Input:  the same workload sampled at rate 1 and at rate 1000; AvgCyclesPerContention of each
Output: 50 and 50
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sampled profiles are estimates** | Every quantity a 1-in-N profiler records is 1/N of the truth, not just the event count. |
| 2 | **Scale the whole record** | Counts and durations are sampled by the same mechanism, so they need the same correction. |
| 3 | **Rate-independence as an invariant** | A derived ratio that moves when you change the sampling rate is the signature of a half-applied correction. |
| 4 | **Cycles are not nanoseconds** | The conversion is a separate, explicit step, and it inherits whatever error the scaling left behind. |

## Hint

Two numbers come out of the same sampler; only one of them is being corrected for it.

## Validate

```bash
make verify
```
