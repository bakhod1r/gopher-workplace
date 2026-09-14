# Make A Slice That Looks Into An Existing Array

**Level:** middle
**Topic:** 10-advanced-topics

## Context

A driver hands you a fixed-size array of counters and a count of how many of its entries are live. The rest of the program wants to range over the live entries and write updates back into the same storage, so a copy is the wrong answer.

## Task

Implement [unsafeslice.go](unsafeslice.go):

1. Return a `[]int64` of length `n` that starts at `a[0]` and uses the array's own storage.
2. Writes through the returned slice must be visible in `a`, and writes to `a` must be visible through the slice.
3. Return `nil` when `a` is nil, when `n < 1`, or when `n` is larger than the array — the view may never reach past the allocation.

Replace the stub body in [unsafeslice.go](unsafeslice.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  View(&[4]int64{1, 2, 3, 4}, 2)
Output: []int64{1, 2}  (len 2, cap 2)
```

**Example 2:**

```
Input:  v := View(&a, 4); v[3] = 99
Output: a[3] == 99
```

_Explanation:_ The slice and the array are the same bytes.

**Example 3:**

```
Input:  View(&a, 5)
Output: nil
```

_Explanation:_ Five elements would run off the end of a four-element array.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **unsafe.Slice** | `unsafe.Slice(ptr, n)` builds a slice header over memory that already exists. |
| 2 | **len versus cap of a view** | The length you pass becomes both the length and the capacity; there is no spare room to append into. |
| 3 | **Views versus copies** | A view aliases the original storage, so its lifetime is the array's lifetime. |

## Hint

`&a[0]` is a `*int64` and `unsafe.Slice` turns it plus a length into a slice.

## Validate

```bash
make verify
```
