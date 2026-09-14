# The Filter That Eats The Profile

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The UI filters the profile at 25%, then the user drags the threshold back to 5% and half the functions never return. Each filter is being applied to the previous filter's output, because the "filtered copy" is not a copy.

## Task

Fix the single planted bug in [filterinplacebug.go](filterinplacebug.go):

1. Find and fix the one bug so filtering leaves the caller's slice untouched.
2. Writing to the result must not reach the input.
3. Two filters over the same profile must both see the full data; order, threshold and guards must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Filter([{a 50} {b 1} {c 20}], 100, 5)
Output: [{a 50} {c 20}], input unchanged
```

**Example 2:**

```
Input:  Filter(in, 100, 25) then Filter(in, 100, 5)
Output: [{a 50}] then [{a 50} {c 20}]
```

**Example 3:**

```
Input:  Filter([{a 50}], 0, 5)
Output: [] (non-nil)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`s[:0]` shares the array** | Appending into it overwrites the caller's elements as it goes. |
| 2 | **Filtering in place is a choice** | Legitimate when you own the slice, destructive when you were handed one. |
| 3 | **The first call looks right** | The damage only shows on the second read of the same data. |

## Hint

The output slice is borrowing the input's memory.

## Validate

```bash
make verify
```
