// Package searchfanout — Gopher Workplace challenge.
package searchfanout

import (
	"context"
	"errors"

	"golang.org/x/sync/errgroup"
)

// QueryShard runs the search on one index shard.
type QueryShard func(ctx context.Context, shard int) ([]string, error)

// ErrNoShards reports a search issued against an empty index.
var ErrNoShards = errors.New("no shards configured")

// SearchShards queries every shard of the index at once and concatenates the
// hits in shard order. errgroup.WithContext hands back a context that is
// cancelled the moment any worker fails — the whole point of the fan-out is
// that one dead shard stops the other shards from scanning for an answer that
// will be thrown away.
//
// Examples:
//
//	SearchShards(ctx, 3 healthy shards) => hits from shards 0,1,2 in order, nil
//	SearchShards(ctx, nil)              => nil, ErrNoShards
//	SearchShards(ctx, shard 0 down)     => nil, errShardDown (other shards cancelled)
func SearchShards(ctx context.Context, shards []QueryShard) ([]string, error) {
	if len(shards) == 0 {
		return nil, ErrNoShards
	}
	g, gctx := errgroup.WithContext(ctx)
	if err := gctx.Err(); err != nil {
		return nil, err
	}
	perShard := make([][]string, len(shards))

	for i, shard := range shards {
		g.Go(func() error {
			// CHANGE CODE BELOW THIS LINE
			hits, err := shard(ctx, i)
			// CHANGE CODE ABOVE THIS LINE
			perShard[i] = hits
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	var all []string
	for _, hits := range perShard {
		all = append(all, hits...)
	}
	return all, nil
}
