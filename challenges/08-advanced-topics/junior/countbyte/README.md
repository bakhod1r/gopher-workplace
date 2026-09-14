# How Many Times Does It Appear

**Level:** junior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A CSV reader needs the field count of a line before it splits it, so it can size the destination slice exactly. Counting separators is cheaper than splitting twice.

## Task

Implement [countbyte.go](countbyte.go):

1. Return how many bytes of `b` equal `c`.
2. Return 0 for a nil or empty slice.
3. Do not allocate.

Replace the stub body in [countbyte.go](countbyte.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Count([]byte("banana"), 'a')
Output: 3
```

**Example 2:**

```
Input:  Count([]byte("banana"), 'z')
Output: 0
```

**Example 3:**

```
Input:  Count(nil, 'a')
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **range over a slice** | The two-value form gives index and element; only the element is needed here. |
| 2 | **Accumulators** | A counter declared before the loop survives every iteration. |
| 3 | **Allocation-free loops** | Reading elements touches memory that already exists. |

## Hint

One counter, one range loop, one comparison.

## Validate

```bash
make verify
```
