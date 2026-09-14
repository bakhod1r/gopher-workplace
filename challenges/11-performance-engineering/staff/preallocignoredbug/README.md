# The Preallocated Slice Is Twice The Size And Half Empty

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A rendering path that was supposed to allocate once per call shows up in the memory profile as one of the biggest allocators in the service. The output has the right names, preceded by exactly as many empty strings, and every large call reallocates part way through. The preallocation and the appends disagree about what was reserved.

## Task

Fix the single planted bug in [preallocignoredbug.go](preallocignoredbug.go):

1. Find and fix the one bug so the output holds only the names, in order.
2. The whole call must perform at most one allocation, at any input size.
3. The result's capacity must not be wildly larger than its contents.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Names([{a 1} {b 2}])
Output: ["a" "b"]
```

**Example 2:**

```
Input:  Names(100 entries)
Output: length 100
```

**Example 3:**

```
Input:  Names(nil)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`make([]T, n)` vs `make([]T, 0, n)`** | The first sets length; the second sets capacity. Only the second pairs with `append`. |
| 2 | **`append` starts after the length** | Preallocating length `n` and appending yields `2n` elements and a reallocation. |
| 3 | **`testing.AllocsPerRun`** | The reliable way to assert an allocation budget, rather than reading it off a profile. |

## Hint

`append` writes past the end of what is already there. How long is the slice already?

## Validate

```bash
make verify
```
