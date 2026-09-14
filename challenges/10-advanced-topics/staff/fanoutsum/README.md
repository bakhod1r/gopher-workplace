# Partial Sums, One Merge

**Level:** staff
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A batch job splits a large array across cores. The first version incremented one shared total under a mutex and ran slower than the single-threaded loop — every core spent its time waiting for the same cache line.

## Task

Implement [fanoutsum.go](fanoutsum.go):

1. Split `nums` across `workers` goroutines and return the total.
2. Give each worker its own accumulator; combine once after they finish.
3. Handle an empty slice and a worker count that is zero, negative, or larger than `len(nums)`.

Replace the stub body in [fanoutsum.go](fanoutsum.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Sum([1 2 3], 2)
Output: 6
```

**Example 2:**

```
Input:  Sum([1 2], 0)
Output: 3
```

_Explanation:_ A bad worker count is clamped, not obeyed.

**Example 3:**

```
Input:  Sum(nil, 4)
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Partial accumulation** | Per-worker slots turn a contended counter into independent writes plus one cheap merge. |
| 2 | **Chunking with a ceiling divide** | `(n+w-1)/w` covers the remainder without a special last chunk. |
| 3 | **Disjoint writes need no lock** | Distinct indices of one slice are distinct memory, so `-race` is satisfied. |

## Hint

Clamp `workers` first, then give worker `w` its own `partial[w]`.

## Validate

```bash
make verify
```
