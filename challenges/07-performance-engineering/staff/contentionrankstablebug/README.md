# The Contention Report That Will Not Sit Still

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The weekly contention report ranks mutex sites by accumulated wait time. Most sites in a large capture share the same coarse wait bucket, and the profile delivers them in whatever order the runtime happened to walk its tables. Two runs over the same capture produce reports whose top twenty differ, so nobody trusts the diff between weeks.

## Task

Fix the single planted bug in [contentionrankstablebug.go](contentionrankstablebug.go):

1. Give the ranking a tie-breaker so equal-weight sites have a defined order.
2. Sites must still be ordered by wait time first, worst to least.
3. The same set of sites must rank identically whatever order it arrives in.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Rank([{b 1} {a 9} {c 5}])
Output: [{a 9} {c 5} {b 1}]
```

**Example 2:**

```
Input:  Rank([{b 5} {a 5}])
Output: [{a 5} {b 5}]
```

**Example 3:**

```
Input:  Rank([{x 3} {y 3} {z 3} {w 3}])
Output: [{w 3} {x 3} {y 3} {z 3}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strict weak ordering** | A comparison that calls two distinct elements equal leaves their order up to the algorithm. |
| 2 | **`sort.Slice` is not stable** | Equal elements may be permuted; only `sort.SliceStable` preserves input order, and input order is itself arbitrary here. |
| 3 | **Total orders make reports diffable** | A secondary key on a unique field is what makes two runs comparable. |

## Hint

Ask what the comparison returns when two sites have the same wait time — and what it should return.

## Validate

```bash
make verify
```
