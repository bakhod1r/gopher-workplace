# Cumulative Cost Adds Up To More Than The Programme Spent

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The cumulative column of the report is larger than the capture it was built from. A shared helper called from two places contributes its cost twice, and a recursive function contributes once for the call and once for itself. Straight chains come out exactly right, so the aggregation looks correct on every small example anyone builds by hand.

## Task

Fix the single planted bug in [callgraphcyclebug.go](callgraphcyclebug.go):

1. Find and fix the one bug so each reachable function contributes its flat cost exactly once.
2. The walk must still terminate on cycles and on self-recursion.
3. The walk must stay linear in the number of edges, and an unknown root must still report 0.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  a(1) -> b(2) -> c(4); Cum("a")
Output: 7
```

**Example 2:**

```
Input:  a(1) -> b(2), a -> c(4), b -> c; Cum("a")
Output: 7
```

**Example 3:**

```
Input:  a(5) -> a; Cum("a")
Output: 5
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Call graphs are not trees** | A function reached by two paths is still one function with one flat cost. |
| 2 | **Visited sets** | The check has to happen before the node is accounted for, not after. |
| 3 | **Cycles and recursion** | Without a guard on entry, an edge back into the walk revisits work that is already counted. |

## Hint

The guard and the accounting are both there. Read them in the order they run.

## Validate

```bash
make verify
```
