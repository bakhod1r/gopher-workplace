# The Diff That Blames The Wrong Function

## Intuition

A diff answers "what changed", and the sign carries the entire meaning. `before - after` and `after - before` have identical magnitudes, so every test that checks *how much* passes and every test that checks *which way* fails. Downstream, `Regressions` filters on `d > 0` and faithfully reports the improvements as regressions.

## Approach

1. Subtract in the direction the field name promises: `after - before`.

## Solution

```go
out[name] = after[name] - before[name]
```

## Walkthrough

For `before{hot:100, cold:100}` and `after{hot:400, cold:25}`, the bug returns `hot:-300, cold:+75`, so the regression report names `cold` — the function that got four times cheaper — and stays silent about `hot`, which got four times more expensive.

## Pitfalls

- Asserting on `abs(delta)`, which passes either way.
- Flipping the sign in the *consumer* instead, so two wrongs agree until someone adds a third caller.
- Naming the parameters `a` and `b`, which is how the order gets lost in the first place.
