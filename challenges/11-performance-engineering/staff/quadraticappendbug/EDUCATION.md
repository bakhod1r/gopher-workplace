# Reversing The Sample List Takes Longer Than Collecting It

## Intuition

`append([]string{n}, out...)` builds a brand-new slice each time: one allocation and one full copy of everything collected so far. Over `n` samples that is `n` allocations and `n²/2` element copies, and it throws away the preallocated capacity on the very first iteration.

## Approach

1. Append each name in arrival order, into the preallocated slice.
2. Reverse the result once at the end.

## Solution

```go
out = append(out, n)
```

with, after the loop:

```go
slices.Reverse(out)
```

Iterating the input backwards and appending is equally linear and needs no second pass:

```go
for i := len(names) - 1; i >= 0; i-- {
	out = append(out, names[i])
}
```

## Walkthrough

At 300,000 samples the buggy version performs about 4.5×10¹⁰ element copies and 300,000 allocations; the fixed version performs 300,000 appends into memory that was reserved before the loop started, and the alloc test pins that down at one allocation for the whole call. The small fixtures pass either way, which is why the scale test is part of the contract rather than an optional extra.

## Pitfalls

- `slices.Insert(out, 0, n)` — the same quadratic shape wearing a nicer name.
- Reversing with a second `make`, which doubles the peak memory for no reason; reverse in place.
- Preallocating with `make([]T, n)` and then appending, which produces `n` zero values followed by the real ones.
