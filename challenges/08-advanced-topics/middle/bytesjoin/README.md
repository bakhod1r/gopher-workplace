# Join In One Allocation

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A CSV writer builds a row per record. Growing the buffer by append alone reallocates and copies several times per row, which is the whole cost of the writer at scale.

## Task

Implement [bytesjoin.go](bytesjoin.go):

1. Concatenate `parts` with `sep` between consecutive elements.
2. Return an empty result for an empty input, and no separator for a single part.
3. Allocate exactly once, with capacity equal to the final length.

Replace the stub body in [bytesjoin.go](bytesjoin.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Join([[a],[bc],[]], ',')
Output: "a,bc,"
```

_Explanation:_ An empty part still gets a separator around it.

**Example 2:**

```
Input:  Join([[solo]], ',')
Output: "solo"
```

_Explanation:_ One part, zero separators.

**Example 3:**

```
Input:  Join(nil, ',')
Output: ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Two-pass sizing** | Sum the lengths first, then write — the size is knowable, so compute it. |
| 2 | **Separator counting** | n parts take n-1 separators; the count is a length, not a guess. |
| 3 | **append with exact capacity** | Appending inside capacity never reallocates, so the total stays at one allocation. |

## Hint

Total is the sum of the part lengths plus `len(parts)-1`.

## Validate

```bash
make verify
```
