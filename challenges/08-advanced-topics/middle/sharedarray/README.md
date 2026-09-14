# Do These Two Slices Touch The Same Memory

**Level:** middle  
**Topic:** 08-advanced-topics

## Context

Two slices handed to the same function may be windows onto one array. If they overlap, a write through one shows up through the other, and an in-place algorithm that assumed independence corrupts its own input. `copy` handles overlap correctly; a hand-written loop usually does not, so the caller has to know.

## Task

Implement `Overlap` in [sharedarray.go](sharedarray.go):

1. Report whether `a` and `b` cover any of the same elements.
2. Slices cut from one array at different offsets must be handled, not just slices that start at the same place.
3. A slice with no elements overlaps nothing.

## Examples

**Example 1:**

```
Input:  base := make([]int, 4); Overlap(base[0:2], base[1:3])
Output: true
```

**Example 2:**

```
Input:  base := make([]int, 4); Overlap(base[0:2], base[2:4])
Output: false
```

**Example 3:**

```
Input:  Overlap(nil, nil)
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`unsafe.SliceData`** | Gives the address of the first element — the identity of the window's start. |
| 2 | **Half-open ranges** | Two ranges intersect when `aStart < bEnd && bStart < aEnd`; adjacency is not overlap. |
| 3 | **Element width** | The end address is start plus `len * unsafe.Sizeof(element)`, not start plus `len`. |

## Hint

Turn each slice into an address range, then ask the standard intersection question.

## Validate

```bash
make verify
```
