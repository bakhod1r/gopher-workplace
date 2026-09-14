# First And Last, In Place

**Level:** junior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A rotation helper in a scheduler moves the head of a queue to the back. Rebuilding the slice to do it allocates once per tick for what is a two-element exchange.

## Task

Implement [swapends.go](swapends.go):

1. Exchange `a[0]` and the last element.
2. Return slices shorter than two elements unchanged.
3. Work in `a`'s own array — do not allocate.

Replace the stub body in [swapends.go](swapends.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  SwapEnds([1 2 3])
Output: [3 2 1]
```

**Example 2:**

```
Input:  SwapEnds([7])
Output: [7]
```

_Explanation:_ Nothing to swap with.

**Example 3:**

```
Input:  SwapEnds(nil)
Output: empty
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Tuple assignment** | `x, y = y, x` evaluates both right-hand sides before assigning, so no temporary is needed. |
| 2 | **Last index** | `len(a)-1`, which is why the length guard has to come first. |
| 3 | **In-place mutation** | The caller sees the change because the array is shared. |

## Hint

Guard the length, then one tuple assignment.

## Validate

```bash
make verify
```
