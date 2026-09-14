# Blank It Without Reallocating

**Level:** junior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A frame buffer is reused every tick. Reallocating it each time hands the garbage collector a fresh megabyte 60 times a second; blanking the one that already exists costs a memclr.

## Task

Implement [zeroslice.go](zeroslice.go):

1. Set every element of `b` to 0.
2. Return `b` with its length and capacity unchanged.
3. Reuse the caller's backing array — do not allocate.

Replace the stub body in [zeroslice.go](zeroslice.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Zero([]int{1,2})
Output: [0 0]
```

**Example 2:**

```
Input:  Zero(make([]int,3,8))
Output: len 3, cap 8
```

_Explanation:_ The header is untouched.

**Example 3:**

```
Input:  Zero(nil)
Output: empty
```

_Explanation:_ Nothing to clear.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The clear builtin** | `clear(s)` writes the zero value to every element in `s[:len(s)]`. |
| 2 | **Backing arrays** | A slice does not own its array exclusively; blanking it is visible through every view. |
| 3 | **Reuse over reallocation** | Reusing storage keeps allocation counts flat in hot loops. |

## Hint

One builtin does the whole job.

## Validate

```bash
make verify
```
