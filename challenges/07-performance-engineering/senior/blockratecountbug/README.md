# Sampled Counts Are Not Real Counts

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

`runtime.SetBlockProfileRate(10000)` records one blocking event in ten thousand. The report built from that profile scales the delays back up and leaves the counts alone, so every call site shows an average block time ten thousand times too long — and the "worst offender" ranking is built on that average.

## Task

Fix the single planted bug in [blockratecountbug.go](blockratecountbug.go):

1. Find and fix the one bug so event counts are scaled by the sampling rate like the delays are.
2. Aggregation across records for one site must still work.
3. A rate of 1 must leave both totals unchanged.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Estimate([{a, 2, 100}], 10)
Output: [{a, events 20, delay 1000}]
```

**Example 2:**

```
Input:  Estimate([{a, 2, 100}], 1)
Output: [{a, events 2, delay 100}]
```

**Example 3:**

```
Input:  MeanDelayNS at rate 1 versus rate 100 on the same samples
Output: the same value
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A sampling rate scales every total** | Counts and durations alike; scaling one and not the other corrupts every ratio. |
| 2 | **Ratios are rate-independent** | Mean delay per event should not move when you change the rate — that is the test. |
| 3 | **Absolute numbers from a profile are estimates** | Useful for comparison, not for exact accounting. |

## Hint

Two totals come out of each sample. Only one of them is scaled.

## Validate

```bash
make verify
```
