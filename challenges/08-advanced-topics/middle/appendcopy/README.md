# Append Without Stomping The Caller

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A config builder hands out slices derived from one shared array. A helper that appends to any of them corrupts the others whenever spare capacity happens to be available — a bug that only shows up under specific sizes.

## Task

Implement [appendcopy.go](appendcopy.go):

1. Return a slice holding the elements of `dst` followed by `v`.
2. Never write into `dst`'s existing array, even when it has spare capacity.
3. Handle a nil `dst`.

Replace the stub body in [appendcopy.go](appendcopy.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  AppendCopy([]int{1,2}, 3)
Output: [1 2 3]
```

**Example 2:**

```
Input:  AppendCopy(backing[:1], 5)
Output: backing[1] unchanged
```

_Explanation:_ The write lands in a fresh array.

**Example 3:**

```
Input:  AppendCopy(nil, 7)
Output: [7]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **append's reuse rule** | `append` writes in place whenever `cap > len`, which is exactly the sharing hazard. |
| 2 | **Explicit copies** | `make` plus `copy` gives storage no other slice refers to. |
| 3 | **Slice aliasing** | Several slices over one array is normal; only writes make it dangerous. |

## Hint

Allocate the result yourself, copy into it, then append.

## Validate

```bash
make verify
```
