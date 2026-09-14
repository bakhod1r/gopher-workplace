# The Quantile That Rounds Up At Scale

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The query engine reports p50, p90 and p99 over sorted column runs. Unit tests
on hand-written runs of a few thousand rows all pass. On production runs of
twenty million rows, the reported p99 is consistently one row too far into the
tail, and it disagrees with the reference implementation by exactly one rank.

## Task

Fix the single planted bug in [quantilebignbug.go](quantilebignbug.go):

1. Make `Index` return the exact nearest-rank index `floor((n-1) * p)`.
2. It must be exact for runs of tens of millions of rows.
3. Small runs must keep the answers they already give.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Index(10, 0.5)
Output: 4
```

**Example 2:**

```
Input:  Index(1001, 0.99)
Output: 990
```

**Example 3:**

```
Input:  Index(20000000, 0.99)
Output: 19799999
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`float32` has a 24-bit mantissa** | Integers above 2^24 (16777216) are not all representable. |
| 2 | **Rounding happens at conversion** | `float32(n-1)` rounds before any multiplication takes place. |
| 3 | **Exactness at scale is a real dial** | A one-rank error is invisible at n=1000 and reportable at n=20000000. |

## Hint

Ask which of the two conversions on that line can change the number it is
given.

## Validate

```bash
make verify
```
