# The Permit Given Back Twice

## Intuition

`Do` acquires exactly one permit. On the error branch it releases two. The
counter `cur` therefore falls one below where it started on every failure, and
`acquire` only blocks while `cur >= limit`, so each failure permanently makes
room for one more concurrent task. The limit does not break loudly; it drifts
upward.

## Approach

1. Recognise that the error path already returns the error correctly.
2. Release once, matching the single acquire at the top.

## Solution

```go
l.release()
```

## Walkthrough

With `limit = 2`, three failing calls in sequence leave `cur` at -3: each does
one `cur++` and two `cur--`. `InFlight` reports -3 where it must report 0, and
that is the deterministic assertion. Under the concurrent run of 400 tasks with
one in three failing, roughly 133 permits leak, so `acquire` stops blocking
almost immediately and the high-water mark climbs into the hundreds against a
limit of 4. The fix keeps `cur` in [0, 4] for the whole run, so `Peak` is at
most 4 and `InFlight` returns to 0.

## Pitfalls

- `defer l.release()` right after `acquire` while leaving both calls in place —
  now the error path releases three times.
- Clamping in `release` with `l.cur = max(l.cur-1, 0)` — `InFlight` looks
  healthy again, but the extra `Signal` still wakes a waiter that should not
  run, so the peak assertion still fails.
- Removing the error branch's releases entirely — the error path then leaks a
  held permit instead, and the limiter deadlocks after `limit` failures.
