# Emptying A Container Without Replacing It

**Level:** middle  
**Topic:** 10-advanced-topics

## Context

Two callers hold the same slice and the same map. Assigning `s = nil` inside a function empties nothing for them — it rebinds a local copy of the header. Emptying a container that other code is holding means writing through it, not replacing it, and `clear` is the built-in that does exactly that for both slices and maps.

## Task

Implement `Reset` in [zerofill.go](zerofill.go):

1. Zero every element of `s` in place, leaving its length and capacity unchanged.
2. Remove every entry of `m`, leaving the map usable.
3. Return `len(s)`, `cap(s)` and `len(m)` afterwards; nil inputs report zeros.

## Examples

**Example 1:**

```
Input:  Reset([]int{1,2,3}, map[string]int{"a":1})
Output: 3, 3, 0
```

**Example 2:**

```
Input:  s := make([]int, 2, 8); Reset(s, nil)
Output: 2, 8, 0
```

**Example 3:**

```
Input:  Reset(nil, nil)
Output: 0, 0, 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`clear` on a slice** | Zeroes `len(s)` elements through the shared array; length and capacity are untouched. |
| 2 | **`clear` on a map** | Removes every entry and keeps the map — and its already-allocated buckets — usable. |
| 3 | **Three ways to "empty"** | `clear(s)` zeroes, `s[:0]` hides, `s = nil` rebinds; only the first is visible to another holder. |

## Hint

One built-in covers both containers.

## Validate

```bash
make verify
```
