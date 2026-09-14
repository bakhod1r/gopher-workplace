# Deduplicate But Keep The Order

**Level:** senior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A tag list arrives with duplicates and must keep the order the user typed. Sorting to deduplicate loses that order; a nested scan is quadratic and shows up as a timeout on the largest accounts.

## Task

Implement [uniqorder.go](uniqorder.go):

1. Return the elements of `in` with later duplicates removed, in first-seen order.
2. Do not modify the input; return an empty result for an empty input.
3. Preallocate the seen set and the result from `len(in)` so neither grows repeatedly.

Replace the stub body in [uniqorder.go](uniqorder.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Unique([b a b c a])
Output: [b a c]
```

_Explanation:_ First occurrence wins.

**Example 2:**

```
Input:  Unique([a a a])
Output: [a]
```

**Example 3:**

```
Input:  Unique(["" a ""])
Output: ["" a]
```

_Explanation:_ The empty string is a value like any other.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Set membership in one lookup** | The comma-ok form answers "seen before" without a second map access. |
| 2 | **map[K]struct{}** | A zero-size value, so the set costs only its keys. |
| 3 | **Sizing from the input** | `len(in)` is the worst case for both structures and is known before the loop. |

## Hint

One map for membership, one output slice, one pass — and size both before the loop.

## Validate

```bash
make verify
```
