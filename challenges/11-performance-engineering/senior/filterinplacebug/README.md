# Filtering Into The Wrong Slice

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The hot-path filter was written to reuse its input array and allocate nothing. It allocates on every call, the result is longer than the input, and the samples that were meant to be dropped are still in it.

## Task

Fix the single planted bug in [filterinplacebug.go](filterinplacebug.go):

1. Find and fix the one bug so only the surviving samples are returned.
2. The result must reuse the input's backing array — no new allocation.
3. Empty input and an all-dropped result both return an empty slice.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  KeepAbove([1 9 2 8], 5)
Output: [9 8]
```

**Example 2:**

```
Input:  KeepAbove([1 2], 5)
Output: []
```

**Example 3:**

```
Input:  KeepAbove([6 7 8], 5)
Output: [6 7 8]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Length versus capacity** | `s[:0]` keeps the array and throws away the length; `s` keeps both. |
| 2 | **Append writes past the length** | Appending to a full-length slice grows a new array — the exact allocation this code exists to avoid. |
| 3 | **In-place filtering consumes its input** | The caller must not keep using the slice it passed in. |

## Hint

`append` writes at `len(kept)`. What is that on the first iteration?

## Validate

```bash
make verify
```
