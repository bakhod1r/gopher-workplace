# The Quantile That Rounds Up At Scale

## Intuition

`float32` carries 24 bits of mantissa, so it represents every integer up to
16777216 exactly and only every other one after that. `n-1` = 19999999 is past
that boundary: converting it to `float32` snaps it to 20000000 before the
multiplication ever happens. `float64` has 53 bits and is exact for every
integer an `int` index can be.

## Approach

1. Keep the formula `floor((n-1) * p)`.
2. Do the arithmetic in `float64`, which `p` already is.
3. Truncate to `int` as before.

## Solution

```go
return int(float64(n-1) * p)
```

## Walkthrough

For n = 20000000, p = 0.99: the correct product is 19999999 × 0.99 =
19799999.01, truncating to 19799999. The buggy path converts 19999999 to
`float32`, getting exactly 20000000, and 0.99 to `float32`, getting
0.99000001. Their product is 19800000.2, truncating to 19800000 — one rank too
far. At n = 1001 both paths give 990, because 1000 is far below 2^24 and the
rounding of 0.99 is not enough to cross an integer boundary; that is why the
small-run tests never caught it.

## Pitfalls

- `int(float32(n-1) * p)` — mixing the types does not help; the `float32(n-1)`
  conversion has already lost the value.
- `math.Floor` around the product — `int()` already truncates toward zero and
  the product is non-negative here, so this changes nothing and needs a new
  import.
- Doing it in integers as `(n - 1) * int(p * 100) / 100` — that rounds `p`
  itself and breaks quantiles that are not two decimal places.
