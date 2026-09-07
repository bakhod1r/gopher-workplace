# The Worker That Ignored the Group Context

## Intuition

`errgroup.WithContext` gives you two things, and the context is the half people drop. The group can cancel it the instant a worker fails, but that signal only reaches goroutines that are watching *that* context. A worker handed the caller's context runs to completion no matter what its siblings did.

## Approach

1. Create the group with `g, gctx := errgroup.WithContext(ctx)`.
2. Pass `gctx` — not `ctx` — into every worker.
3. Write each shard's hits into `perShard[i]` so ordering does not depend on scheduling.
4. Return the first error from `g.Wait()`, otherwise the flattened hits.

## Solution

```go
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
			hits, err := shard(gctx, i)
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
```

## Walkthrough

- `failure_cancels_the_scanners` starts three workers: shard 0 fails immediately, shards 1 and 2 park until their context ends.
- The group cancels `gctx` as soon as shard 0 returns `errShardDown`.
- With the defect the scanners are watching the caller's context, which nobody cancels; their bounded wait runs out and they report `errNotStopped`.
- Passing `gctx` makes both scanners observe `context.Canceled`, and `g.Wait()` still returns `errShardDown`.

## Pitfalls

- The defect: the worker calls `shard(ctx, i)` instead of `shard(gctx, i)`, so the group's cancellation reaches nobody. Fix: use `gctx`.
- Ignoring `gctx` entirely with `errgroup.Group{}` when the workers do cancellable I/O.
- Appending to a shared slice from workers instead of indexing — a data race and an unstable order.
- Returning `gctx.Err()` from `SearchShards`; the caller wants the shard's error, which `g.Wait()` already carries.
