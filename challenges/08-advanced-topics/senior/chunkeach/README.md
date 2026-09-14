# Walk A Slice In Fixed Blocks

**Level:** senior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A batch uploader sends records in groups of 500. Building each group with `append` into a fresh slice allocates a copy of the entire dataset on the way through, for data that is already contiguous.

## Task

Implement [chunkeach.go](chunkeach.go):

1. Call `fn` with successive views of `a` of length `size`, the last one possibly shorter.
2. Do nothing when `size < 1`, `fn` is nil, or `a` is empty.
3. Pass views into `a` — do not copy and do not allocate.

Replace the stub body in [chunkeach.go](chunkeach.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Each([1 2 3 4 5], 2, fn)
Output: [1 2], [3 4], [5]
```

**Example 2:**

```
Input:  Each([1 2 3 4], 2, fn)
Output: [1 2], [3 4]
```

_Explanation:_ An exact multiple produces no empty trailing chunk.

**Example 3:**

```
Input:  Each([1 2], 10, fn)
Output: [1 2]
```

_Explanation:_ One short chunk.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Clamping the upper bound** | `j = min(i+size, len(a))` is what makes the final short chunk fall out naturally. |
| 2 | **Callback iteration** | Handing out views keeps ownership with the caller of Each. |
| 3 | **Guarding the step** | A step of 0 or less would loop forever; reject it before the loop. |

## Hint

Step by `size` and clamp the end of each chunk to `len(a)`.

## Validate

```bash
make verify
```
