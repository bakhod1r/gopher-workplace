# Split Off The First Element

**Level:** junior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A command-line parser peels arguments one at a time. Copying the remaining arguments at every step turns a linear walk into a quadratic one for no benefit.

## Task

Implement [headtail.go](headtail.go):

1. Return `a[0]`, a view of the remaining elements, and true.
2. Return `0, nil, false` for a nil or empty slice.
3. The tail must share `a`'s array — do not copy.

Replace the stub body in [headtail.go](headtail.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  HeadTail([1 2 3])
Output: 1, [2 3], true
```

**Example 2:**

```
Input:  HeadTail([9])
Output: 9, [], true
```

_Explanation:_ One element leaves an empty tail.

**Example 3:**

```
Input:  HeadTail(nil)
Output: 0, nil, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reslicing from an index** | `a[1:]` starts the view one element in; the array is untouched. |
| 2 | **Empty is not missing** | A one-element input has a head and an empty tail — different from no head at all. |
| 3 | **Multiple return values** | The ok result carries the "nothing there" case without a sentinel. |

## Hint

`a[1:]` is legal whenever `len(a) >= 1`, including when it yields an empty slice.

## Validate

```bash
make verify
```
