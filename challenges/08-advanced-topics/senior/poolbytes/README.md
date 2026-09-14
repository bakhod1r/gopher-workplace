# What A Pool Of Slices Costs

**Level:** senior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A hot formatter was moved onto a `sync.Pool` to stop allocating a scratch buffer per call. The allocation count barely moved, and the profile now shows allocations inside `Put` itself.

## Task

Fix the single planted bug in [poolbytes.go](poolbytes.go):

1. Render `n` in decimal using a buffer borrowed from the pool.
2. Return the buffer when done and produce the correct string every call.
3. Allocate at most once per call — only the result string may allocate.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Format(1234)
Output: "1234"
```

**Example 2:**

```
Input:  Format(-7)
Output: "-7"
```

**Example 3:**

```
Input:  Format(1234) in a loop
Output: at most 1 allocation per call
```

_Explanation:_ Putting the buffer back must be free.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Boxing into an interface** | `Put` takes `any`; a slice header does not fit in a word, so it is heap-boxed. |
| 2 | **Pools of pointers** | A `*[]byte` is one word, so storing it needs no box. |
| 3 | **Measuring the fix** | AllocsPerRun is what separates a real improvement from a plausible one. |

## Hint

`Put` takes an `any`. Ask what it costs to put a three-word slice header into a one-word interface.

## Validate

```bash
make verify
```
