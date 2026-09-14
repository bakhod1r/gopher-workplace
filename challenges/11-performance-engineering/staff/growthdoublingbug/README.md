# The Sample Buffer Reallocates On Every Append

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A capture buffer that manages its own storage is quadratic: half a million samples take minutes and allocate half a million arrays. The growth step is a constant, so every append past the initial capacity copies the entire buffer to make room for exactly one more element.

## Task

Fix the single planted bug in [growthdoublingbug.go](growthdoublingbug.go):

1. Find and fix the one bug so the storage grows geometrically.
2. 100,000 appends must trigger at most a few dozen growths, and 400,000 must finish in well under three seconds.
3. The samples and their order must not change, and the minimum capacity of 8 must remain.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  20 Adds
Output: Len() == 20, samples in order
```

**Example 2:**

```
Input:  100000 Adds
Output: at most a few dozen capacity changes
```

**Example 3:**

```
Input:  one Add on a fresh buffer
Output: Cap() >= 8
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Geometric growth amortises** | Doubling makes `n` appends cost O(n) in total; a constant step makes them O(n²). |
| 2 | **The copy is the cost** | Each growth copies everything already stored, so the number of growths is what matters. |
| 3 | **Why `append` does this for you** | The runtime's growth policy exists precisely to keep this amortised; hand-rolled storage must reproduce it. |

## Hint

Sum the copies for a constant growth step, then for a doubling one.

## Validate

```bash
make verify
```
