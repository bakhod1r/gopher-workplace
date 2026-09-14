# A Trace Span That Ends Before It Starts

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A handful of spans in every trace have an end timestamp earlier than their start — a clock stepped while they were open. Their negative durations are being added to the total, so the summarised time for a batch is lower than the time of its slowest single span, and occasionally negative. Meanwhile the instantaneous spans, which are perfectly good data, are the ones being thrown away.

## Task

Fix the single planted bug in [spanendbeforestartbug.go](spanendbeforestartbug.go):

1. Find and fix the one bug so spans with `End < Start` are dropped and counted.
2. Zero-length spans must be kept and contribute 0.
3. `Total` must never include a negative duration.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Summarize([{a 0 10} {b 50 40}])
Output: {Total:10 Dropped:1}
```

**Example 2:**

```
Input:  Summarize([{a 5 5} {b 0 10}])
Output: {Total:10 Dropped:0}
```

**Example 3:**

```
Input:  Summarize([{a 9 1} {b 5 4}])
Output: {Total:0 Dropped:2}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Validate the invariant, not a neighbour of it** | The rule is `End >= Start`; equality is the legal edge, not the illegal one. |
| 2 | **Clock skew is real** | Wall clocks step; spans measured across a step produce impossible durations. |
| 3 | **Drop loudly** | Counting what was discarded is what turns a silent wrong total into a visible data-quality signal. |

## Hint

Read the condition aloud against the sentence in the doc comment.

## Validate

```bash
make verify
```
