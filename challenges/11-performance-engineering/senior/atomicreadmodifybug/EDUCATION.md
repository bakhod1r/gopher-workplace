# Every Id Is One Behind, And The First One Is Zero

## Intuition

`Add` already performs the read-modify-write as a single indivisible step and returns the result. Loading first and adding afterwards splits it into two steps: the returned value is stale, and under concurrency two callers can load the same value before either adds.

## Approach

1. Return what `Add(1)` returns.

## Solution

```go
return s.n.Add(1)
```

## Walkthrough

Single-threaded, the bug is a plain off-by-one: the first call loads 0, increments to 1, and returns 0. Concurrently it is worse — two goroutines can both load 5 and both return 5, so the ids are not unique. The uniqueness test catches that, and it catches it reliably because 800 claims across 8 goroutines will interleave; but note that the sequential tests fail on their own, which is the honest way to find this rather than relying on a race to reproduce.

## Pitfalls

- A `CompareAndSwap` retry loop written for something `Add` already does — more code, more room for exactly this mistake.
- Mixing `atomic` access with an occasional plain read of the same field; every access must go through the atomic type.
- Starting a sequence at 0 when 0 is the domain's "absent" value.
