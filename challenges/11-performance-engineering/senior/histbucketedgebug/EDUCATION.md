# Half The Samples In The Wrong Bucket

## Intuition

`int(x)` in Go already truncates toward zero. Adding a half first turns that truncation into rounding-to-nearest, which is a different bucketing scheme entirely.

## Approach

1. Drop the rounding term and truncate.

## Solution

```go
i := int(v / width)
```

## Walkthrough

With the bug and a width of 10, a value of 5 computes `int(0.5+0.5) = 1` and lands in `[10,20)` — a sample of 5ms reported as being in the 10–20ms bucket. Every percentile read off the histogram inherits the shift.

## Pitfalls

- `math.Round` in a bucketing function; the operation wanted is `floor`.
- Fixing the boundary with an `if v == boundary` special case instead of the arithmetic.
- Comparing a shifted histogram's percentiles against exact ones and blaming sampling error.
