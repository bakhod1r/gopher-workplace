# The Builder Reallocates Its Way Through Every Deep Stack

## Intuition

A `strings.Builder` with no reservation starts empty and grows by doubling. Each growth allocates a new array and copies the bytes written so far, so a 64-frame stack pays several allocations and several copies of an output whose exact length was already known before the loop began.

## Approach

1. Reserve the computed size with `Grow`.

## Solution

```go
sb.Grow(n)
```

## Walkthrough

`n` is the exact final length: the sum of the frame lengths plus one separator between each pair. `Grow(n)` makes the single append path fit without growth, so the only allocation left is the builder's buffer itself — which `String()` then hands over without copying, because `Builder` is designed to avoid that final copy.

Note that `Grow` on an oversized estimate is not free either: it reserves memory that is never used. Here the estimate is exact, which is the case worth reaching for.

## Pitfalls

- `Grow` inside the loop, which reserves repeatedly and can be worse than not calling it.
- Copying a non-zero `strings.Builder` — it panics on use after being copied, which is what the `noCopy` check enforces.
- Reaching for `strings.Join`, which is correct and allocates once too; the lesson here is what `Grow` does, and `Join` uses exactly this technique internally.
