# Make Room For Exactly n More

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A decoder knows the record count from the header before it reads any record. Letting `append` discover the size doubles the array through every power of two and copies the data each time.

## Task

Implement [growexact.go](growexact.go):

1. Return a slice with `a`'s elements and room for `n` more appends.
2. Return `a` unchanged when it already has the spare capacity.
3. Otherwise allocate exactly `len(a)+n` capacity and copy; treat a negative `n` as 0.

Replace the stub body in [growexact.go](growexact.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Grow(make([]int,2,2), 6)
Output: len 2, cap 8
```

**Example 2:**

```
Input:  Grow(make([]int,2,16), 4)
Output: the same array
```

_Explanation:_ The room is already there.

**Example 3:**

```
Input:  Grow(nil, 3)
Output: len 0, cap 3
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Spare capacity** | `cap(a)-len(a)` is how many appends fit before the next growth. |
| 2 | **Sizing once** | One correctly sized allocation replaces a chain of doublings and copies. |
| 3 | **Idempotence** | Growing a slice that is already big enough must not shrink or reallocate it. |

## Hint

Compare `cap(a)-len(a)` against `n` before deciding to allocate.

## Validate

```bash
make verify
```
