# The Call Graph Walk That Re-expands Shared Nodes

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The profile summariser attributes cumulative time to each function by walking the call graph from a root. Real call graphs are not trees: helpers are reached from several callers, and mutually recursive functions form cycles. The traversal is bounded by a step limit so a bad graph fails fast rather than burning a CPU, and against production captures it is that limit, not an answer, that comes back.

## Task

Fix the single planted bug in [callgraphcyclebug.go](callgraphcyclebug.go):

1. Make the walk skip any function it has already expanded, wherever in the graph it is reached from.
2. Cumulative time must charge each reachable function exactly once.
3. A graph with a cycle away from the root, and a graph of 5000 chained diamonds, must both complete inside the step limit.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  main(5) -> work(7);  Cumulative("main")
Output: 12
```

**Example 2:**

```
Input:  main(1) -> a(2), b(2); a -> d(4); b -> d(4);  Cumulative("main")
Output: 9
```

**Example 3:**

```
Input:  main(1) -> a(2); a -> b(3); b -> a;  Cumulative("main")
Output: 6
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Visited sets in graph traversal** | A graph is not a tree; without a visited check a DAG is exponential and a cycle is unbounded. |
| 2 | **Where the guard belongs** | Marking a node is useless if the check only applies to one node. |
| 3 | **Bounded traversal** | A step limit turns a runaway walk into a fast, reportable failure instead of a hang. |

## Hint

The visited map is populated on every node. Read the condition that consults it.

## Validate

```bash
make verify
```
