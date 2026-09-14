# Appending To A Caller's Slice Rewrites Data It Still Owns

**Level:** senior  
**Topic:** 08-advanced-topics

## Context

A helper appends one element and returns the result. Callers that pass a full slice see exactly what they expect. Callers that pass a *prefix* of a longer slice — `buf[:n]`, the shape every parser produces — find the element after the prefix silently overwritten, because the helper's append found spare capacity and used it. Two callers appending to the same base get each other's values.

## Task

Fix the single planted bug in [capassume.go](capassume.go):

1. Find and fix the one bug so nothing beyond `len(s)` in the caller's array is written.
2. The returned slice must be independent: writing through it must not reach the caller's array.
3. The returned contents must not change, and nil and empty inputs must still work.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Add([]int{1,2}, 3)
Output: [1 2 3]
```

**Example 2:**

```
Input:  base := make([]int,4) filled with 7; Add(base[:2], 9)
Output: base[2] is still 7
```

**Example 3:**

```
Input:  Add(nil, 1)
Output: [1]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`append` reuses spare capacity** | It only allocates when `len == cap`; otherwise it writes into the array you were handed. |
| 2 | **The three-index slice** | `s[:len(s):len(s)]` caps the capacity, forcing the next append to allocate. |
| 3 | **Who owns capacity** | A prefix of someone else's buffer carries their bytes past its length; treat that region as theirs. |

## Hint

The result is correct. What happens to the element just past the end of `s` is not.

## Validate

```bash
make verify
```
