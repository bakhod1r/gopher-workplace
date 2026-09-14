# Each Shard Inherits the Last One's Grave

## Intuition

Per-iteration contexts should be siblings hanging off one parent. Feeding each iteration's child back in as the next iteration's parent builds a chain instead — and every link in that chain was already cancelled at the end of its own pass, so shard two starts life dead.

## Approach

1. Derive each shard's context from the caller's `ctx` every time.
2. Keep the `cancel()` right after the visit so each budget dies with its own iteration.
3. Sum the rows and return the first failure.
4. If a variable must carry the parent, it holds `ctx` — never the previous child.

## Solution

```go
// Package shardsweep — Gopher Workplace challenge.
package shardsweep

import (
	"context"
	"time"
)

// VisitShard runs the sweep task against one shard.
type VisitShard func(ctx context.Context, shard string) (int, error)

// SweepShards visits the shards in order, giving each one its own perShard
// budget derived from the caller's context. Every shard is a sibling: releasing
// one shard's budget must leave the next shard exactly as it was.
//
// It returns the number of rows the sweep touched and the first failure.
//
// Examples:
//
//	SweepShards(ctx, 3 shards, time.Second, ok task)      => rows from all 3, nil
//	SweepShards(ctx, nil, time.Second, ok task)           => 0, nil
//	SweepShards(cancelled ctx, 3 shards, time.Second, ok) => 0, context.Canceled
func SweepShards(ctx context.Context, shards []string, perShard time.Duration, visit VisitShard) (int, error) {
	rows := 0
	parent := ctx

	for _, shard := range shards {
		shardCtx, cancel := context.WithTimeout(parent, perShard)
		n, err := visit(shardCtx, shard)
		cancel()

		parent = ctx

		if err != nil {
			return rows, err
		}
		rows += n
	}
	return rows, nil
}
```

## Walkthrough

- `all_shards` visits shard-0 under an hour-long budget; it touches ten rows and `cancel()` releases the budget.
- The defect then sets `parent` to that just-cancelled context, so shard-1's context is derived from a dead parent and is born cancelled.
- The task's own `ctx.Err()` check returns `context.Canceled`, and the sweep reports `10, context.Canceled` after two calls.
- Keeping `parent` pinned to `ctx` makes all three shards siblings, and the sweep returns `30, nil`.

## Pitfalls

- The defect: `parent = shardCtx` chains each iteration onto the previous, cancelled one. Fix: keep deriving from `ctx`.
- `ctx, cancel = context.WithTimeout(ctx, ...)` in a loop — the same chain, written more compactly.
- `defer cancel()` inside the loop, which avoids the chain but holds every timer until the function returns.
- Reading the sweep's status from a shard context: its deadline is the shard's, not the sweep's.
