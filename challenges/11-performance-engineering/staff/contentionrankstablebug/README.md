# The Contention Report Reshuffles Itself Between Runs

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Two captures of the same steady-state workload produce reports that diff against each other on hundreds of lines, all of them sites blocked for identical rounded durations. Nothing about the contention changed — only the order the equal sites came out in. Diffing one week's report against the next has become useless, and re-ranking a report that is already ranked moves its rows around again.

## Task

Fix the single planted bug in [contentionrankstablebug.go](contentionrankstablebug.go):

1. Find and fix the one bug so the ordering is total: blocked nanoseconds descending, ties broken by name ascending.
2. `Rank` must keep sorting in place and returning its argument.
3. Ranking an already ranked report must leave it unchanged, and 200,000 sites must rank in well under three seconds.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Rank([{b 5} {a 5} {c 9}])
Output: [{c 9} {a 5} {b 5}]
```

**Example 2:**

```
Input:  Rank([{z 3} {m 3} {a 3}])
Output: [{a 3} {m 3} {z 3}]
```

**Example 3:**

```
Input:  Rank([{a 1}])
Output: [{a 1}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Total vs partial order** | A comparison that calls two distinct rows equal leaves their order to the algorithm. |
| 2 | **`sort.Slice` is not stable** | It may permute equal elements, and which permutation you get depends on the input layout. |
| 3 | **Reports are diffed** | An ordering that is not a function of the data makes every diff noise. |

## Hint

What does the comparison say about two sites blocked for the same time?

## Validate

```bash
make verify
```
