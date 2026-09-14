# One Deploy Added Forty Million Time Series

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A label that used to carry the route template started carrying the request id. The aggregator kept working exactly as written — one series per distinct label value — and the metrics backend fell over by lunchtime. The aggregator is supposed to have a cardinality budget: the first few label values get their own series, everything after that is counted together.

## Task

Fix the single planted bug in [labelcardinalitybug.go](labelcardinalitybug.go):

1. Find and fix the one bug so at most `MaxSeries` label values are given their own series and the rest are folded into `Other`.
2. Label values are admitted in first-seen order, and an admitted label keeps its series for the rest of the pass.
3. No value may be dropped: the sum over the returned map equals the sum over the input.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  [{a 1} {b 2} {a 3}]
Output: {a:4, b:2}
```

**Example 2:**

```
Input:  8 distinct routes, then 3 samples with distinct ids worth 5 each
Output: 9 series; other == 15
```

**Example 3:**

```
Input:  500000 samples, every label distinct
Output: at most 9 series; total still 500000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cardinality is memory** | Every distinct label value is a series that is stored, indexed, and queried forever. |
| 2 | **Admission vs accumulation** | The budget applies when a key is first admitted; a key already admitted keeps accumulating. |
| 3 | **Degrade, do not drop** | Folding past the budget keeps the totals exact and only loses the breakdown. |

## Hint

The budget is counted. Where is it enforced?

## Validate

```bash
make verify
```
