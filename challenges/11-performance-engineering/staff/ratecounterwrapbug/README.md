# A Restart Shows Up As Eighteen Quintillion Requests Per Second

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Every deploy puts one sample of 1.8e19 into the throughput panel, which rescales the axis and flattens the real traffic into the baseline. The counter is `uint64` and monotonic while the process lives; a restart sets it back to a small number, and the difference between consecutive scrapes is then computed on unsigned values that cannot go negative. Meanwhile an interval where the counter did not move — a genuinely idle minute — is dropped from the series instead of being recorded as zero.

## Task

Fix the single planted bug in [ratecounterwrapbug.go](ratecounterwrapbug.go):

1. Find and fix the one bug so a scrape pair that spans a restart is discarded and an unchanged counter reports a rate of zero.
2. The rate over an increase must not change, and `MaxRate` must stay allocation-free.
3. Two million scrapes must still be scanned in well under three seconds.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Rate({0 100}, {2 140})
Output: 20, true
```

**Example 2:**

```
Input:  Rate({0 100}, {5 100})
Output: 0, true
```

**Example 3:**

```
Input:  Rate({0 5000000}, {1 12})
Output: 0, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unsigned subtraction** | `a - b` on `uint64` with `a < b` wraps to a value near 2^64 rather than going negative. |
| 2 | **Counter resets** | A monotonic counter that decreases has not decreased; the process behind it was replaced. |
| 3 | **Discard vs. zero** | No-data and zero-rate are different answers, and a panel that conflates them lies in both directions. |

## Hint

Which comparison between `cur.Counter` and `prev.Counter` actually means "this process is not the one that produced the previous scrape"?

## Validate

```bash
make verify
```
