# Appending To A Caller's Slice Rewrites Data It Still Owns

## Intuition

`append` is not a pure function of its argument. When `cap(s) > len(s)` it writes `v` into the array it was given and returns a longer view of the same memory. For a slice that is a prefix of a larger buffer, that byte belongs to the caller — and is very often still in use.

## Approach

1. Cap the capacity at the length before appending, so `append` has no spare room and must allocate.

## Solution

```go
return append(s[:len(s):len(s)], v)
```

## Walkthrough

`s[:len(s):len(s)]` is the full slice expression: low, high, max. Setting max equal to high makes `cap == len`, so the append allocates a fresh array, copies, and writes `v` into memory the caller has never seen. `base[2]` keeps its 7, and the returned slice can be written to without reaching back.

The independence test is the second half of the contract and the reason `append(s, v)` is wrong even when the caller does not care about the tail: with spare capacity, the result *shares* the caller's array, so a later write through the result corrupts the caller's data instead.

The two-calls-from-one-base test shows the failure at its most confusing: under the bug, `a` and `b` are views of the same array and both read `2`, so a value one caller appended appears in another caller's result.

## Pitfalls

- `append([]int(nil), s...)` then appending — correct, but it copies twice when the slice is large.
- Applying the three-index form everywhere; inside a function that owns its buffer, reusing capacity is the optimisation, not the bug.
- Returning `s[:len(s)+1]` after writing directly, which is the same aliasing with the reallocation removed.
