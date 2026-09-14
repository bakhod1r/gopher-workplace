# The Label Map With No Cardinality Cap

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The in-process metrics aggregator groups observations by label and exposes the busiest labels to the scrape endpoint. The `Counter` type was given a limit precisely because a caller will eventually put something unique into a label. Last week a handler started tagging observations with the request id, and the process grew until the OOM killer took it — the counter had one bucket per request.

## Task

Fix the single planted bug in [labelcardinalitybug.go](labelcardinalitybug.go):

1. Find and fix the one bug so `Observe` respects the counter's limit.
2. A label the counter already tracks must always be counted under its own name.
3. A new label arriving when the counter is full must be folded into `OverflowLabel`, so `Total` still equals the number of observations.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  c := NewCounter(8); c.ObserveAll([]string{"get", "get", "put"}); c.Get("get")
Output: 2
```

**Example 2:**

```
Input:  c := NewCounter(2); observe "get", "put", then "req-1", "req-2", "req-3"; c.Distinct()
Output: 3   (get, put, __other__)
```

**Example 3:**

```
Input:  the same counter; c.Get("__other__"), c.Total()
Output: 3, 5
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cardinality is a memory bound** | A map keyed by user input grows with the input, not with the workload. |
| 2 | **Look up before you insert** | `m[k]++` on a missing key inserts it; the comma-ok read is what tells you whether it is new. |
| 3 | **Shedding without losing the total** | Folding into a catch-all bucket keeps the sum honest, unlike dropping the observation. |
| 4 | **Scale as the test** | The dial is 100000 distinct labels: correct at three, unbounded at a hundred thousand. |

## Hint

`c.counts[label]++` cannot tell the difference between a label the counter already tracks and one it has never seen.

## Validate

```bash
make verify
```
