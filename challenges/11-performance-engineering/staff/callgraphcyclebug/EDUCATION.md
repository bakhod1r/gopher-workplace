# Cumulative Cost Adds Up To More Than The Programme Spent

## Intuition

The visited set does two jobs: it stops the walk from looping, and it stops a node from being counted twice. Accounting for a node before consulting the set keeps the first job and loses the second. The walk still terminates — the guard is reached, one statement late — so nothing hangs, and the only symptom is a number that is too large by the flat cost of every node with more than one incoming edge.

## Approach

1. Consult the visited set on entry.
2. Only account for the node once that check has passed.

## Solution

```go
if seen[n] {
	return
}
total += g.Flat[n]
```

## Walkthrough

On a chain every node has exactly one incoming edge, so the buggy order and the correct one agree — which is why a hand-built example rarely catches this. It needs a second path into the same node: a shared helper, a diamond, or a cycle. `TestCumCountsASharedCalleeOnce` is the two-line version, `TestCumOverRecursion` the one-node version, and `TestCumScalesOverADenseGraph` is the same fault at fifty thousand nodes, where the total comes out at very nearly double.

## Pitfalls

- Marking the node visited after the recursive loop rather than before it, which turns a cycle into unbounded recursion.
- Using one visited set per branch of the walk, which double counts diamonds again and makes the cost exponential in the depth.
- Assuming cumulative cost is always the sum over paths — in a profile it is the cost of the reachable set, and a function that appears twice on one path is still charged once.
