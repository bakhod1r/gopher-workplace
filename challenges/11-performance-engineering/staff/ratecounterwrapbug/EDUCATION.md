# A Restart Shows Up As Eighteen Quintillion Requests Per Second

## Intuition

There are two interesting relations between consecutive scrapes of a monotonic counter, and the guard picks the wrong one. Equality means the counter did not move: a real rate of zero. Strict decrease is the impossible case — the only thing that can produce it is a process that restarted, so the interval crosses two different counters and no rate exists for it.

## Approach

1. Discard the pair when the counter went backwards.
2. Let the equal case fall through, where the subtraction gives a delta of zero.

## Solution

```go
if cur.Counter < prev.Counter {
	return 0, false
}
```

Everything below the guard is then reached only when `cur.Counter >= prev.Counter`, so the unsigned subtraction is always a real delta.

## Walkthrough

The buggy guard looks like a sensible short-circuit — "nothing changed, nothing to report" — and it makes the common idle case return a plausible value, just with the wrong second result. The damage is on the path it fails to cover: `5_000_000 - 12` on `uint64` is about 1.8e19, returned as a valid rate. `TestRateAcrossARestartIsDiscarded` pins the flag, `TestRateAcrossARestartReportsNoSpike` pins the value, and `TestMaxRateIgnoresTheRestart` pins the consequence: one wrapped interval becomes the maximum of the whole series.

## Pitfalls

- Clamping the spike (`if delta > someLimit`) instead of detecting the reset. The threshold is a guess, and a real traffic burst eventually exceeds it.
- Converting to `int64` before subtracting, which is correct only while both values stay under 2^63.
- Treating the reset interval as the new counter's value (`rate = cur.Counter / dt`), which invents traffic for a window the process did not exist through.
