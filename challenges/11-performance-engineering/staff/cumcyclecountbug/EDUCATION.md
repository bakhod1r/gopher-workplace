# The Call Tree Reports More Cycles Than Were Sampled

## Intuition

`Cum(c)` returns `c.Flat` plus everything under `c`. Writing `c.Flat + Cum(c)` adds the child's own cycles a second time. Every node except the root is counted twice, and because the doubling happens at every level the error compounds as the tree gets deeper.

## Approach

1. Start from the node's own flat cycles.
2. Add each child's cumulative total, and nothing else.

## Solution

```go
total := n.Flat
for _, c := range n.Children {
	total += Cum(c)
}
return total
```

## Walkthrough

The buggy line reads like "the child's own cycles, plus what the child called", which is the correct sentence attached to the wrong expression: `Cum(c)` is already that whole sentence. A single-child, single-level tree makes the mistake nearly invisible — root 1, child 2 gives 5 instead of 3, which looks like a plausible number.

`TestCumCountsEachFrameOnce` pins the shape at two levels, and `TestCumMatchesFlatSumOnALargeTree` states the invariant directly on 200,000 nodes: the root total is the sum of every flat, so any double counting anywhere shows up as a mismatch. `TestCumAllocatesNothing` keeps the fix from turning into a memo table the walk does not need.

## Pitfalls

- Adding `n.Flat` inside the child loop instead of before it, which multiplies the node's own cycles by its child count.
- Treating a merged call *graph* as a tree: when a node is reachable by two paths, a plain recursive walk counts its subtree once per path.
- Recomputing `Cum` per child inside another loop, which turns a linear walk into a quadratic one on wide trees.
