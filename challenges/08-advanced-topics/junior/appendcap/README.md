# Capacity Grows In Jumps, Not One At A Time

**Level:** junior  
**Topic:** 08-advanced-topics

## Context

Appending to a slice looks like it adds one element's worth of room each time. It does not. When the backing array is full, `append` allocates a bigger one, copies everything across, and leaves spare room so that the next several appends are free. That spare room is the difference between `len` and `cap`.

## Task

Implement `CapAfterAppends` in [appendcap.go](appendcap.go):

1. Start from a nil `[]int` and append `n` elements one at a time.
2. Return the capacity of the resulting slice.
3. Treat a negative `n` as zero.

## Examples

**Example 1:**

```
Input:  CapAfterAppends(0)
Output: 0
```

**Example 2:**

```
Input:  CapAfterAppends(1)
Output: 1
```

**Example 3:**

```
Input:  CapAfterAppends(3)
Output: 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **len vs cap** | `len` is how many elements exist; `cap` is how many fit before the next reallocation. |
| 2 | **Amortised growth** | Growing by a factor means `n` appends cost O(n) in total, not O(n²). |
| 3 | **The policy is not a promise** | The exact capacities are the runtime's business and have changed between releases — measure, do not assume. |

## Hint

The answer is whatever `cap` says after the loop; do not try to predict it arithmetically.

## Validate

```bash
make verify
```
