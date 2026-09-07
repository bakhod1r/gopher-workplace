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

		// CHANGE CODE BELOW THIS LINE
		parent = shardCtx
		// CHANGE CODE ABOVE THIS LINE

		if err != nil {
			return rows, err
		}
		rows += n
	}
	return rows, nil
}
