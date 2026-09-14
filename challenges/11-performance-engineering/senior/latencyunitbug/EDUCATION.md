# Every Fast Request Is Recorded As Zero Milliseconds

## Intuition

`time.Duration` is an `int64` count of nanoseconds. `d / time.Millisecond` is therefore integer division: it discards the remainder before the conversion to `float64` ever happens.

## Approach

1. Do the division in floating point, not in `Duration` arithmetic.

## Solution

```go
out = append(out, float64(d)/float64(time.Millisecond))
```

`d.Seconds() * 1000` is equivalent and names the unit explicitly.

## Walkthrough

For 1500µs the buggy code computes `1500000ns / 1000000ns == 1`, converts that to `1.0`, and the half millisecond is gone. For 250µs it computes 0, so the request is recorded as taking no time. Whole-millisecond durations divide exactly, which is why examples built from round numbers never expose the bug.

## Pitfalls

- `float64(d / time.Millisecond)` versus `float64(d) / float64(time.Millisecond)` — the parentheses are the whole bug.
- Truncating at conversion time and then computing percentiles, which quantises the distribution before it is summarised.
- Storing latencies as integer milliseconds at ingestion; the precision cannot be recovered later.
