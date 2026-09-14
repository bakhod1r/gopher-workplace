# Search From The Back

**Level:** junior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A log parser needs the last separator on a line so it can split off the trailing field. Scanning forward and remembering the newest hit works, but the backward scan is shorter and stops sooner.

## Task

Implement [lastindex.go](lastindex.go):

1. Return the index of the last byte in `b` equal to `c`.
2. Return -1 when `c` does not appear, including for a nil or empty slice.
3. Do not allocate.

Replace the stub body in [lastindex.go](lastindex.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  LastIndex([]byte("abcb"), 'b')
Output: 3
```

**Example 2:**

```
Input:  LastIndex([]byte("abc"), 'z')
Output: -1
```

**Example 3:**

```
Input:  LastIndex(nil, 'a')
Output: -1
```

_Explanation:_ An empty slice has no occurrences.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Descending loops** | `i := len(b)-1; i >= 0; i--` visits every index exactly once, newest first. |
| 2 | **Sentinel returns** | -1 is out of the valid index range, so it can stand for "absent". |
| 3 | **Allocation-free scans** | Indexing a slice reads memory that already exists. |

## Hint

Start at `len(b)-1` and return on the first match.

## Validate

```bash
make verify
```
