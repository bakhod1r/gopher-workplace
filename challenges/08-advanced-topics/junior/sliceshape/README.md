# Report Length And Capacity

**Level:** junior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A memory review asks why a slice holding four elements is pinning a megabyte. The answer is in the capacity, which nobody was printing.

## Task

Implement [sliceshape.go](sliceshape.go):

1. Return `len(a)` and `cap(a)`, in that order.
2. Return `0, 0` for a nil slice.
3. Do not allocate.

Replace the stub body in [sliceshape.go](sliceshape.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Shape(make([]int,2,8))
Output: 2, 8
```

**Example 2:**

```
Input:  Shape(a[6:]) with len(a)==8
Output: 2, 2
```

_Explanation:_ Capacity is measured from the new start.

**Example 3:**

```
Input:  Shape(a[2:4:6])
Output: 2, 4
```

_Explanation:_ The third index sets the capacity.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The slice header** | Three words: data pointer, length, capacity — `len` and `cap` read the last two. |
| 2 | **Capacity after reslicing** | It runs from the slice's start to the end of the backing array. |
| 3 | **Three-index slicing** | `a[lo:hi:max]` caps capacity at `max-lo`, which stops appends from reaching further. |

## Hint

Two builtins, one return statement.

## Validate

```bash
make verify
```
