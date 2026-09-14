# The Call Graph Walk That Re-expands Shared Nodes

## Intuition

`visited[name] = true` runs for every node, so the bookkeeping is complete. The guard that reads it is narrowed by `&& name == root`, so it only ever stops the walk from re-entering the entry point. Any other repeat — a helper reached twice, a cycle that does not pass through the root — is expanded again from scratch.

## Approach

1. See that the guard is a cycle-and-sharing check, and that it must apply to every node.
2. Drop the `name == root` conjunct.
3. Leave the rest alone: `visited[name] = true` after the guard, and the step limit, are already correct.

## Solution

```go
if visited[name] {
	return 0, nil
}
```

## Walkthrough

Take the diamond: `main(1)` calls `a(2)` and `b(2)`, both of which call `d(4)`. With the bug, `rec("d")` runs twice — `visited["d"]` is true the second time but `"d" != "main"`, so the guard does not fire and 4 is charged again. `Cumulative` returns 13 instead of 9.

The cycle case is worse. `main -> a -> b -> a` never revisits `main`, so nothing ever stops it: `rec` alternates between `a` and `b` until the step counter passes 50000 and `ErrStepLimit` comes back. That is the failure mode the step limit exists to convert into a fast error instead of a hang.

At scale, 5000 chained diamonds — `a_i` calls `b_i` and `c_i`, both of which call `a_{i+1}` — doubles the expansions per level, so the buggy walk is 2^levels and hits the limit within microseconds. With the guard applied to every node, each of the 15001 nodes is expanded once, the walk takes about 20000 steps, and the total is 15001.

Note that `main -> a -> main` passes with the bug present: that cycle does re-enter the root, which is the one case the narrowed guard catches.

## Pitfalls

- Marking the node before the guard (`visited[name] = true` then `if visited[name]`): the check is now always true and every walk returns 0.
- Using a per-path visited set that is unmarked on the way out: cycles terminate, but the diamond charges `d` twice again — that computes cumulative over paths, not over nodes.
- Raising `StepLimit`: the exponential walk still exists, and the failure becomes a hang instead of an error.
