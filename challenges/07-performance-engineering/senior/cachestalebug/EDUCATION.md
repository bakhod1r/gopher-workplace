# The Bounded Cache That Is Not

## Intuition

The cache is two structures — a map of values and a slice recording insertion order. Eviction removes the key from the slice and leaves the map entry behind, so the bound applies to the bookkeeping and not to the memory.

## Approach

1. Delete the evicted key from the map as well as from the order list.

## Solution

```go
delete(c.m, oldest)
```

## Walkthrough

`New(2)` then putting `a`, `b`, `c` pushes the order list to three, so `a` is dropped from it. Without the `delete`, `c.m` still holds `a` — `Get("a")` is a hit, `Len` is 3 and keeps climbing, and `Keys` disagrees with `Len`. Deleting the map entry restores both the bound and the eviction semantics.

## Pitfalls

- Trusting `len(c.order)` as the cache size metric, which is exactly the number that stays flat while the map grows.
- Evicting inside `Get` instead, which makes the bound depend on read traffic.
- `c.order = c.order[1:]` also keeps the underlying array alive as it walks forward; for a long-lived cache prefer `copy` plus a reslice, or a ring — a separate concern from this bug.
